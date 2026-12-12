package service

import (
	"context"

	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// CreateScene allocates or updates a scene.
func (s *SmsServerService) CreateScene(ctx context.Context, rq *v1.CreateSceneRequest) (*v1.SceneReply, error) {
	log.C(ctx).Infow("CreateScene function called", "extCode", rq.ExtCode, "app", rq.App)
	return s.biz.Scenes().Create(ctx, rq)
}

// ListScene returns a page of scenes.
func (s *SmsServerService) ListScene(ctx context.Context, rq *v1.ListSceneRequest) (*v1.ListSceneResponse, error) {
	log.C(ctx).Infow("ListScene function called")
	return s.biz.Scenes().List(ctx, rq)
}
