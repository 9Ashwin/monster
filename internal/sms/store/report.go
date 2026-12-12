package store

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
)

// ReportStore persists daily and monthly billing aggregates.
type ReportStore interface {
	UpsertDetail(ctx context.Context, detail *model.ReportDetailM) error
	DeleteDetailsByDate(ctx context.Context, date string) error
	ListDetailsByMonth(ctx context.Context, month string, opts ...meta.ListOption) (int64, []*model.ReportDetailM, error)
	AggregateMonth(ctx context.Context, month string) ([]*ReportAggregate, error)
	UpsertReport(ctx context.Context, report *model.ReportM) error
	DeleteReportsByMonth(ctx context.Context, month string) error
	ListReports(ctx context.Context, month string, opts ...meta.ListOption) (int64, []*model.ReportM, error)
}

// ReportAggregate is the monthly roll-up of report details.
type ReportAggregate struct {
	FiscalYear         string  `gorm:"column:fiscal_year"`
	Brand              string  `gorm:"column:brand"`
	IO                 string  `gorm:"column:io"`
	DemanderID         int64   `gorm:"column:demander_id"`
	MarketingProgramID int     `gorm:"column:marketing_program_id"`
	Provider           string  `gorm:"column:provider"`
	MessageType        string  `gorm:"column:message_type"`
	DeliveryNum        int     `gorm:"column:delivery_num"`
	SucceedNum         int     `gorm:"column:succeed_num"`
	ReachedNum         int     `gorm:"column:reached_num"`
	Parts              int     `gorm:"column:parts"`
	Cost               float64 `gorm:"column:cost"`
}

type reportStore struct {
	ds *datastore
}

func newReportStore(ds *datastore) *reportStore {
	return &reportStore{ds: ds}
}

func (d *reportStore) db(ctx context.Context) *gorm.DB {
	return d.ds.Core(ctx)
}

// UpsertDetail writes one daily aggregate, replacing the row on conflict.
func (d *reportStore) UpsertDetail(ctx context.Context, detail *model.ReportDetailM) error {
	return d.db(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "date"}, {Name: "ext_code"}, {Name: "provider"},
			{Name: "message_type"}, {Name: "demander_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"month", "fiscal_year", "brand", "io", "marketing_program_id", "region",
			"msg_delivery_num", "msg_succeed_num", "msg_reached_num", "msg_parts",
			"unit_price", "cost", "updated_at",
		}),
	}).Create(detail).Error
}

// DeleteDetailsByDate removes the daily rows before a rebuild.
func (d *reportStore) DeleteDetailsByDate(ctx context.Context, date string) error {
	return d.db(ctx).Where("date = ?", date).Delete(&model.ReportDetailM{}).Error
}

// ListDetailsByMonth returns daily details for a month.
func (d *reportStore) ListDetailsByMonth(ctx context.Context, month string, opts ...meta.ListOption) (int64, []*model.ReportDetailM, error) {
	o := meta.NewListOptions(opts...)
	o.Filters["month"] = month

	var list []*model.ReportDetailM
	var count int64
	err := d.db(ctx).
		Where(o.Filters).
		Offset(o.Offset).
		Limit(o.Limit).
		Order("date desc, id desc").
		Find(&list).
		Offset(-1).
		Limit(-1).
		Count(&count).Error

	return count, list, err
}

// AggregateMonth rolls details up into monthly report rows.
func (d *reportStore) AggregateMonth(ctx context.Context, month string) ([]*ReportAggregate, error) {
	var rows []*ReportAggregate
	err := d.db(ctx).Model(&model.ReportDetailM{}).
		Select(`fiscal_year, brand, io, demander_id, marketing_program_id, provider, message_type,
			SUM(msg_delivery_num) AS delivery_num,
			SUM(msg_succeed_num) AS succeed_num,
			SUM(msg_reached_num) AS reached_num,
			SUM(msg_parts) AS parts,
			SUM(cost) AS cost`).
		Where("month = ?", month).
		Group("fiscal_year, brand, io, demander_id, marketing_program_id, provider, message_type").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// UpsertReport writes one monthly aggregate.
func (d *reportStore) UpsertReport(ctx context.Context, report *model.ReportM) error {
	return d.db(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "month"}, {Name: "brand"}, {Name: "io"},
			{Name: "demander_id"}, {Name: "provider"}, {Name: "message_type"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"fiscal_year", "marketing_program_id", "msg_delivery_num",
			"msg_succeed_num", "msg_reached_num", "msg_parts", "cost", "updated_at",
		}),
	}).Create(report).Error
}

// DeleteReportsByMonth removes monthly rows before a rebuild.
func (d *reportStore) DeleteReportsByMonth(ctx context.Context, month string) error {
	return d.db(ctx).Where("month = ?", month).Delete(&model.ReportM{}).Error
}

// ListReports returns monthly report rows.
func (d *reportStore) ListReports(ctx context.Context, month string, opts ...meta.ListOption) (int64, []*model.ReportM, error) {
	o := meta.NewListOptions(opts...)
	if month != "" {
		o.Filters["month"] = month
	}

	var list []*model.ReportM
	var count int64
	err := d.db(ctx).
		Where(o.Filters).
		Offset(o.Offset).
		Limit(o.Limit).
		Order("month desc, id desc").
		Find(&list).
		Offset(-1).
		Limit(-1).
		Count(&count).Error

	return count, list, err
}
