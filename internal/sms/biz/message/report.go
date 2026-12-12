package message

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/types"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// AILIYUNReport updates message history with Aliyun delivery reports.
func (b *messageBiz) AILIYUNReport(ctx context.Context, rq *v1.AILIYUNReportListRequest) error {
	reports := make([]v1.MessageReportItem, 0, len(rq.AILIYUNReportList))
	for _, item := range rq.AILIYUNReportList {
		status := "DELIVRD"
		if !item.Success {
			status = "UNDELIVERED"
		}
		reports = append(reports, v1.MessageReportItem{
			MessageID: item.BizId,
			Mobile:    item.PhoneNumber,
			Status:    status,
			DoneTime:  item.ReportTime,
			Code:      item.ErrCode,
			Message:   item.ErrMsg,
		})
	}

	if len(reports) == 0 {
		return nil
	}
	return b.Report(ctx, &v1.MessageReportRequest{Provider: string(types.ProviderTypeAliyun), Reports: reports})
}

// Report normalizes provider delivery reports and writes them back to history.
func (b *messageBiz) Report(ctx context.Context, rq *v1.MessageReportRequest) error {
	if len(rq.Reports) == 0 {
		return nil
	}

	for _, item := range rq.Reports {
		if item.MessageID == "" {
			continue
		}

		count, list, err := b.ds.Histories().List(ctx,
			meta.WithFilter(map[string]any{"message_id": item.MessageID}),
			meta.WithLimit(1),
		)
		if err != nil {
			return fmt.Errorf("report: fetch message %q: %w", item.MessageID, err)
		}
		if count == 0 {
			log.C(ctx).Warnw("report: unknown message id", "messageId", item.MessageID)
			continue
		}

		history := list[0]
		history.ReportStatus = b.reportStatus(item.Status)
		history.ReportTime = parseReportTime(item.DoneTime)
		if rq.Provider != "" {
			history.Provider = strings.ToUpper(rq.Provider)
		}
		history.Report = appendReport(history.Report, item)

		if err := b.ds.Histories().Update(ctx, history); err != nil {
			return fmt.Errorf("report: update message %q: %w", item.MessageID, err)
		}
	}

	return nil
}

func (b *messageBiz) reportStatus(raw string) string {
	if _, ok := b.reachStatus[strings.ToUpper(strings.TrimSpace(raw))]; ok {
		return types.ReportStatusDelivered
	}
	return types.ReportStatusUndelivered
}

func appendReport(existing string, item v1.MessageReportItem) string {
	reports := make([]v1.MessageReportItem, 0, 2)
	if existing != "" {
		_ = json.Unmarshal([]byte(existing), &reports)
	}
	reports = append(reports, item)

	payload, err := json.Marshal(reports)
	if err != nil {
		return existing
	}
	return string(payload)
}

func parseReportTime(value string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04:05 -0700"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed
		}
	}
	return time.Now()
}
