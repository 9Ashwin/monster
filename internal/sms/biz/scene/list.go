package scene

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// List returns a filtered page of scenes.
func (s *sceneBiz) List(ctx context.Context, rq *v1.ListSceneRequest) (*v1.ListSceneResponse, error) {
	filters := map[string]any{}
	if rq.ExtCode > 0 {
		filters["ext_code"] = rq.ExtCode
	}
	if rq.App != "" {
		filters["app"] = rq.App
	}
	if rq.Brand != "" {
		filters["brand"] = rq.Brand
	}
	if rq.TemplateCode != "" {
		filters["template_code"] = rq.TemplateCode
	}

	count, list, err := s.ds.Scenes().List(ctx,
		meta.WithFilter(filters),
		meta.WithLimit(rq.Limit),
		meta.WithOffset(rq.Offset),
	)
	if err != nil {
		return nil, fmt.Errorf("scene: list: %w", err)
	}

	scenes := make([]*v1.SceneReply, 0, len(list))
	for _, item := range list {
		scenes = append(scenes, toReply(item))
	}
	return &v1.ListSceneResponse{TotalCount: count, Scenes: scenes}, nil
}
