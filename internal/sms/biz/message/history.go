package message

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/store"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// History returns a page of message history.
func (b *messageBiz) History(ctx context.Context, rq *v1.ListHistoryRequest) (*v1.ListHistoryResponse, error) {
	filter := store.HistoryFilter{
		Mobile:       rq.Mobile,
		Status:       rq.Status,
		ReportStatus: rq.ReportStatus,
		ExtCode:      rq.ExtCode,
		Limit:        int(rq.Limit),
		Offset:       int(rq.Offset),
	}

	if rq.TemplateCode != "" {
		tm, err := b.ds.Templates().Fetch(ctx, map[string]any{"template_code": rq.TemplateCode})
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errno.ErrTemplateNotFound
			}
			return nil, fmt.Errorf("history: fetch template %q: %w", rq.TemplateCode, err)
		}
		filter.TemplateID = tm.ID
	}

	start, err := parseBoundary(rq.StartTime, false)
	if err != nil {
		return nil, fmt.Errorf("history: parse start time: %w", err)
	}
	end, err := parseBoundary(rq.EndTime, true)
	if err != nil {
		return nil, fmt.Errorf("history: parse end time: %w", err)
	}
	filter.StartTime = start
	filter.EndTime = end

	count, list, err := b.ds.Histories().Search(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("history: search: %w", err)
	}

	histories := make([]*v1.HistoryReply, 0, len(list))
	for _, item := range list {
		histories = append(histories, toHistoryReply(item))
	}
	return &v1.ListHistoryResponse{TotalCount: count, Histories: histories}, nil
}

func toHistoryReply(item *model.HistoryM) *v1.HistoryReply {
	reply := &v1.HistoryReply{
		ID:                 item.ID,
		Mobile:             item.Mobile,
		Status:             item.Status,
		Content:            item.Content,
		Code:               item.Code,
		Message:            item.Message,
		MessageID:          item.MessageID,
		MessageTemplateID:  item.MessageTemplateID,
		ExtCode:            item.ExtCode,
		Brand:              item.Brand,
		MarketingProgramId: item.MarketingProgramID,
		DemanderId:         item.DemanderID,
		Provider:           item.Provider,
		MessageType:        item.MessageType,
		Region:             item.Region,
		Parts:              item.Parts,
		ReportStatus:       item.ReportStatus,
	}
	if !item.SendTime.IsZero() {
		reply.SendTime = item.SendTime.Format("2006-01-02 15:04:05")
	}
	if !item.ReportTime.IsZero() {
		reply.ReportTime = item.ReportTime.Format("2006-01-02 15:04:05")
	}
	if !item.CreatedAt.IsZero() {
		reply.CreatedAt = item.CreatedAt.Format("2006-01-02 15:04:05")
	}
	return reply
}

func parseBoundary(value string, endOfDay bool) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02", value, time.Local); err == nil {
		if endOfDay {
			return parsed.Add(24 * time.Hour), nil
		}
		return parsed, nil
	}
	return time.ParseInLocation(time.RFC3339, value, time.Local)
}
