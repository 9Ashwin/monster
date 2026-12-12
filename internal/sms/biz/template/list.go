package template

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// List retrieves a page of templates.
func (t *templateBiz) List(ctx context.Context, rq *v1.ListTemplateRequest) (*v1.ListTemplateResponse, error) {
	opts := []meta.ListOption{meta.WithOffset(rq.Offset), meta.WithLimit(rq.Limit)}
	filters := map[string]any{}
	if rq.Brand != "" {
		filters["brand"] = rq.Brand
	}
	if rq.ExtCode > 0 {
		filters["ext_code"] = rq.ExtCode
	}
	opts = append(opts, meta.WithFilter(filters))

	count, list, err := t.ds.Templates().List(ctx, rq.TemplateCode, opts...)
	if err != nil {
		log.C(ctx).Errorw(err, "failed to list templates")
		return nil, fmt.Errorf("template: list: %w", err)
	}

	templates := make([]*v1.TemplateReply, 0, len(list))
	for _, item := range list {
		templates = append(templates, toTemplateReply(item))
	}

	log.C(ctx).Debugw("listed templates", "count", len(templates))
	return &v1.ListTemplateResponse{TotalCount: count, Templates: templates}, nil
}
