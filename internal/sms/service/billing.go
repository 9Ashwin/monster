package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ashwinyue/monster/internal/sms/model"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// CreateDemander creates a billing cost center.
func (s *SmsServerService) CreateDemander(ctx context.Context, rq *v1.CreateDemanderRequest) (*v1.DemanderReply, error) {
	return s.biz.Billing().CreateDemander(ctx, rq)
}

// ListDemanders returns a page of cost centers.
func (s *SmsServerService) ListDemanders(ctx context.Context, rq *v1.ListDemanderRequest) (*v1.ListDemanderResponse, error) {
	return s.biz.Billing().ListDemanders(ctx, rq)
}

// UpdateDemander updates a cost center.
func (s *SmsServerService) UpdateDemander(ctx context.Context, id int64, rq *v1.UpdateDemanderRequest) error {
	return s.biz.Billing().UpdateDemander(ctx, id, rq)
}

// DeleteDemander removes a cost center.
func (s *SmsServerService) DeleteDemander(ctx context.Context, id int64) error {
	return s.biz.Billing().DeleteDemander(ctx, id)
}

// ListReports returns monthly billing reports.
func (s *SmsServerService) ListReports(ctx context.Context, rq *v1.ReportQuery) (*v1.ReportListResponse, error) {
	count, list, err := s.billing.ListReports(ctx, rq.Month, rq.Limit, rq.Offset)
	if err != nil {
		return nil, fmt.Errorf("billing: list reports: %w", err)
	}

	reports := make([]*v1.ReportReply, 0, len(list))
	for _, item := range list {
		reports = append(reports, toReportReply(item))
	}
	return &v1.ReportListResponse{TotalCount: count, Reports: reports}, nil
}

// ListReportDetails returns daily billing details for a month.
func (s *SmsServerService) ListReportDetails(ctx context.Context, rq *v1.ReportQuery) (*v1.ReportDetailListResponse, error) {
	count, list, err := s.billing.ListDetails(ctx, rq.Month, rq.Limit, rq.Offset)
	if err != nil {
		return nil, fmt.Errorf("billing: list details: %w", err)
	}

	details := make([]*v1.ReportDetailReply, 0, len(list))
	for _, item := range list {
		details = append(details, toReportDetailReply(item))
	}
	return &v1.ReportDetailListResponse{TotalCount: count, Details: details}, nil
}

// RebuildReport recomputes billing aggregates for a day and/or month.
func (s *SmsServerService) RebuildReport(ctx context.Context, rq *v1.RebuildReportRequest) error {
	day := time.Now()
	if rq.Date != "" {
		parsed, err := time.ParseInLocation("2006-01-02", rq.Date, time.Local)
		if err != nil {
			return fmt.Errorf("billing: invalid date %q: %w", rq.Date, err)
		}
		day = parsed
	}

	if rq.Date != "" {
		if err := s.billing.RebuildDay(ctx, day); err != nil {
			return err
		}
	}

	month := rq.Month
	if month == "" {
		month = day.Format("2006-01")
	}
	if err := s.billing.RebuildMonth(ctx, month); err != nil {
		return err
	}

	log.C(ctx).Infow("billing report rebuilt", "date", rq.Date, "month", month)
	return nil
}

func toReportReply(item *model.ReportM) *v1.ReportReply {
	return &v1.ReportReply{
		ID:                 item.ID,
		Month:              item.Month,
		FiscalYear:         item.FiscalYear,
		Brand:              item.Brand,
		IO:                 item.IO,
		DemanderId:         item.DemanderID,
		MarketingProgramId: item.MarketingProgramID,
		Provider:           item.Provider,
		MessageType:        item.MessageType,
		MsgDeliveryNum:     item.MsgDeliveryNum,
		MsgSucceedNum:      item.MsgSucceedNum,
		MsgReachedNum:      item.MsgReachedNum,
		MsgParts:           item.MsgParts,
		Cost:               item.Cost,
	}
}

func toReportDetailReply(item *model.ReportDetailM) *v1.ReportDetailReply {
	return &v1.ReportDetailReply{
		ID:                 item.ID,
		Date:               item.Date.Format("2006-01-02"),
		Month:              item.Month,
		FiscalYear:         item.FiscalYear,
		Brand:              item.Brand,
		IO:                 item.IO,
		DemanderId:         item.DemanderID,
		MarketingProgramId: item.MarketingProgramID,
		ExtCode:            item.ExtCode,
		Provider:           item.Provider,
		Region:             item.Region,
		MessageType:        item.MessageType,
		MsgDeliveryNum:     item.MsgDeliveryNum,
		MsgSucceedNum:      item.MsgSucceedNum,
		MsgReachedNum:      item.MsgReachedNum,
		MsgParts:           item.MsgParts,
		UnitPrice:          item.UnitPrice,
		Cost:               item.Cost,
	}
}
