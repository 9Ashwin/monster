package template

import (
	"context"
	"github.com/ashwinyue/monster/internal/sms/cache"
	"github.com/ashwinyue/monster/internal/sms/store"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/redis/go-redis/v9"
)

// IBiz defines methods used to handle template request.
type IBiz interface {
	Create(ctx context.Context, rq *v1.CreateTemplateRequest) (*v1.CreateTemplateResponse, error)
	Get(ctx context.Context, id int64) (*v1.TemplateReply, error)
	List(ctx context.Context, rq *v1.ListTemplateRequest) (*v1.ListTemplateResponse, error)
	Update(ctx context.Context, id int64, rq *v1.UpdateTemplateRequest) error
	Delete(ctx context.Context, id int64) error
}

// templateBiz struct implements the IBiz interface.
type templateBiz struct {
	ds  store.IStore
	rds *redis.Client
	//	 todo 这里可以封装一个cache的结构，用来实现cache的具体方法
	orgCache *cache.OrgCache
}

func New(ds store.IStore, rds *redis.Client) *templateBiz {
	orgCache := cache.NewOrgCache(rds)
	return &templateBiz{ds: ds, rds: rds, orgCache: orgCache}
}
