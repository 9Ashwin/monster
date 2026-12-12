package template

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/ashwinyue/monster/internal/sms/cache"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/types"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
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
	//	 TODO: wrap a cache struct here to implement the concrete cache methods.
	orgCache *cache.OrgCache
}

func New(ds store.IStore, rds *redis.Client) *templateBiz {
	orgCache := cache.NewOrgCache(rds)
	return &templateBiz{ds: ds, rds: rds, orgCache: orgCache}
}

// invalidate drops the cache-aside entries the send path reads. Without this,
// an updated template or rate-limit rule would keep serving stale data until
// the cache TTL expires.
func (t *templateBiz) invalidate(ctx context.Context, templateCode string) {
	if t.rds == nil || templateCode == "" {
		return
	}
	keys := []string{types.WrapperTemplate(templateCode), types.WrapperTemplateCfg(templateCode)}
	if err := t.rds.Del(ctx, keys...).Err(); err != nil {
		log.C(ctx).Warnw("template: invalidate cache", "templateCode", templateCode, "err", err)
	}
}
