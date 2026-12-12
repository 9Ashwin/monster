// Package billing aggregates message history into daily and monthly billing
// reports. It is the money path of the gateway: every accepted message is
// attributed to a brand, marketing program and cost center.
package billing

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/pkg/log"
)

const (
	defaultUnitPrice      = 0.035
	defaultInterval       = 10 * time.Minute
	dateLayout            = "2006-01-02"
	monthLayout           = "2006-01"
	defaultReachStatusCSV = "DELIVRD,DELIVERED,1000"
)

// Options configures prices and report rebuilding.
type Options struct {
	UnitPrices        map[string]float64 `json:"unit-prices" mapstructure:"unit-prices"`
	ReachStatus       []string           `json:"reach-status" mapstructure:"reach-status"`
	AggregateInterval time.Duration      `json:"aggregate-interval" mapstructure:"aggregate-interval"`
}

// DefaultOptions returns the gateway defaults.
func DefaultOptions() Options {
	return Options{
		UnitPrices: map[string]float64{
			types.MessageTypeSMS: defaultUnitPrice,
			types.MessageTypeMMS: 0.15,
			types.MessageTypeAIM: 0.0802,
		},
		ReachStatus:       strings.Split(defaultReachStatusCSV, ","),
		AggregateInterval: defaultInterval,
	}
}

// Service rebuilds and queries billing aggregates.
type Service struct {
	ds   store.IStore
	opts Options
	now  func() time.Time
}

// New creates a billing service.
func New(ds store.IStore, opts Options) *Service {
	if len(opts.UnitPrices) == 0 {
		opts.UnitPrices = DefaultOptions().UnitPrices
	}
	if len(opts.ReachStatus) == 0 {
		opts.ReachStatus = DefaultOptions().ReachStatus
	}
	if opts.AggregateInterval <= 0 {
		opts.AggregateInterval = defaultInterval
	}
	return &Service{ds: ds, opts: opts, now: time.Now}
}

// RebuildDay recomputes the daily detail rows for day and refreshes the month.
func (s *Service) RebuildDay(ctx context.Context, day time.Time) error {
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	next := day.AddDate(0, 0, 1)

	rows, err := s.ds.Histories().AggregateDaily(ctx, day, next, s.opts.ReachStatus)
	if err != nil {
		return fmt.Errorf("billing: aggregate %s: %w", day.Format(dateLayout), err)
	}

	demanders, err := s.demanderIndex(ctx)
	if err != nil {
		return err
	}

	if err := s.ds.Reports().DeleteDetailsByDate(ctx, day.Format(dateLayout)); err != nil {
		return fmt.Errorf("billing: clear details %s: %w", day.Format(dateLayout), err)
	}

	for _, row := range rows {
		if row.DeliveryNum == 0 {
			continue
		}

		price := s.price(row.MessageType)
		io, fiscalYear := "", fiscalYearOf(day)
		if demander, ok := demanders[row.DemanderID]; ok {
			io = demander.IO
			if demander.FiscalYear != "" {
				fiscalYear = demander.FiscalYear
			}
		}

		detail := &model.ReportDetailM{
			Date:               day,
			Month:              day.Format(monthLayout),
			FiscalYear:         fiscalYear,
			Brand:              row.Brand,
			IO:                 io,
			DemanderID:         row.DemanderID,
			MarketingProgramID: row.MarketingProgramID,
			ExtCode:            row.ExtCode,
			Provider:           row.Provider,
			Region:             row.Region,
			MessageType:        row.MessageType,
			MsgDeliveryNum:     row.DeliveryNum,
			MsgSucceedNum:      row.SucceedNum,
			MsgReachedNum:      row.ReachedNum,
			MsgParts:           row.Parts,
			UnitPrice:          price,
			Cost:               float64(row.Parts) * price,
		}
		if err := s.ds.Reports().UpsertDetail(ctx, detail); err != nil {
			return fmt.Errorf("billing: upsert detail %s/%d: %w", day.Format(dateLayout), row.ExtCode, err)
		}
	}

	return s.RebuildMonth(ctx, day.Format(monthLayout))
}

// RebuildMonth recomputes the monthly report rows from daily details.
func (s *Service) RebuildMonth(ctx context.Context, month string) error {
	if _, err := time.Parse(monthLayout, month); err != nil {
		return fmt.Errorf("billing: invalid month %q: %w", month, err)
	}

	rows, err := s.ds.Reports().AggregateMonth(ctx, month)
	if err != nil {
		return fmt.Errorf("billing: aggregate month %s: %w", month, err)
	}

	if err := s.ds.Reports().DeleteReportsByMonth(ctx, month); err != nil {
		return fmt.Errorf("billing: clear report %s: %w", month, err)
	}

	for _, row := range rows {
		report := &model.ReportM{
			Month:              month,
			FiscalYear:         row.FiscalYear,
			Brand:              row.Brand,
			IO:                 row.IO,
			DemanderID:         row.DemanderID,
			MarketingProgramID: row.MarketingProgramID,
			Provider:           row.Provider,
			MessageType:        row.MessageType,
			MsgDeliveryNum:     row.DeliveryNum,
			MsgSucceedNum:      row.SucceedNum,
			MsgReachedNum:      row.ReachedNum,
			MsgParts:           row.Parts,
			Cost:               row.Cost,
		}
		if err := s.ds.Reports().UpsertReport(ctx, report); err != nil {
			return fmt.Errorf("billing: upsert report %s: %w", month, err)
		}
	}
	return nil
}

// ListReports returns monthly report rows.
func (s *Service) ListReports(ctx context.Context, month string, limit, offset int64) (int64, []*model.ReportM, error) {
	return s.ds.Reports().ListReports(ctx, month, withPage(limit, offset)...)
}

// ListDetails returns daily detail rows for a month.
func (s *Service) ListDetails(ctx context.Context, month string, limit, offset int64) (int64, []*model.ReportDetailM, error) {
	if month == "" {
		month = s.now().Format(monthLayout)
	}
	return s.ds.Reports().ListDetailsByMonth(ctx, month, withPage(limit, offset)...)
}

// Run rebuilds recent days periodically until ctx is cancelled. Today is
// rebuilt on every tick because providers keep pushing reports all day.
func (s *Service) Run(ctx context.Context) {
	s.rebuildRecent(ctx)

	ticker := time.NewTicker(s.opts.AggregateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.rebuildRecent(ctx)
		}
	}
}

func (s *Service) rebuildRecent(ctx context.Context) {
	now := s.now()
	for _, day := range []time.Time{now.AddDate(0, 0, -1), now} {
		if err := s.RebuildDay(ctx, day); err != nil {
			log.Errorw(err, "billing: rebuild day", "date", day.Format(dateLayout))
		}
	}
}

func (s *Service) demanderIndex(ctx context.Context) (map[int64]*model.DemanderM, error) {
	_, list, err := s.ds.Demanders().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("billing: list demanders: %w", err)
	}

	index := make(map[int64]*model.DemanderM, len(list))
	for _, demander := range list {
		index[demander.ID] = demander
	}
	return index, nil
}

func (s *Service) price(messageType string) float64 {
	if price, ok := s.opts.UnitPrices[strings.ToUpper(messageType)]; ok {
		return price
	}
	if price, ok := s.opts.UnitPrices[messageType]; ok {
		return price
	}
	return defaultUnitPrice
}

func fiscalYearOf(day time.Time) string {
	return fmt.Sprintf("FY%d", day.Year())
}

func withPage(limit, offset int64) []meta.ListOption {
	return []meta.ListOption{meta.WithLimit(limit), meta.WithOffset(offset)}
}
