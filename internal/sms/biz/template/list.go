package template

import (
	"context"
	"fmt"

	"github.com/jinzhu/copier"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// List retrieves a page of templates.
//
// Copying a template reply is a shallow struct copy, so it runs inline: the
// per-item goroutines this used to spawn only added scheduling and a map round
// trip without any parallelism to gain.
func (t *templateBiz) List(ctx context.Context, rq *v1.ListTemplateRequest) (*v1.ListTemplateResponse, error) {
	count, list, err := t.ds.Templates().List(ctx, rq.TemplateCode, meta.WithOffset(rq.Offset), meta.WithLimit(rq.Limit))
	if err != nil {
		log.C(ctx).Errorw(err, "failed to list templates")
		return nil, fmt.Errorf("template: list: %w", err)
	}

	templates := make([]*v1.TemplateReply, 0, len(list))
	for _, item := range list {
		reply := &v1.TemplateReply{}
		if err := copier.Copy(reply, item); err != nil {
			return nil, fmt.Errorf("template: copy reply for %q: %w", item.TemplateCode, err)
		}
		reply.CreatedAt = item.CreatedAt.Format("2006-01-02 15:04:05")
		reply.UpdatedAt = item.UpdatedAt.Format("2006-01-02 15:04:05")
		templates = append(templates, reply)
	}

	log.C(ctx).Debugw("listed templates", "count", len(templates))
	return &v1.ListTemplateResponse{TotalCount: count, Templates: templates}, nil
}

// ListWithBadPerformance is kept as a teaching example of N+1 style copying; it
// is not wired to any route.
func (t *templateBiz) ListWithBadPerformance(ctx context.Context, rq *v1.ListTemplateRequest) (*v1.ListTemplateResponse, error) {
	count, list, err := t.ds.Templates().List(ctx, rq.TemplateCode, meta.WithOffset(rq.Offset), meta.WithLimit(rq.Limit))
	if err != nil {
		log.C(ctx).Errorw(err, "failed to list templates")
		return nil, fmt.Errorf("template: list: %w", err)
	}

	templates := make([]*v1.TemplateReply, 0, len(list))
	for _, item := range list {
		templateReply := &v1.TemplateReply{}
		if err := copier.Copy(templateReply, item); err != nil {
			return nil, fmt.Errorf("template: copy reply for %q: %w", item.TemplateCode, err)
		}
		templateReply.CreatedAt = item.CreatedAt.Format("2006-01-02 15:04:05")
		templateReply.UpdatedAt = item.UpdatedAt.Format("2006-01-02 15:04:05")
		templates = append(templates, templateReply)
	}

	return &v1.ListTemplateResponse{TotalCount: count, Templates: templates}, nil
}
