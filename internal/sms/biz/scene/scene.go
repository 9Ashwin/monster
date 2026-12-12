package scene

import (
	"context"

	"github.com/ashwinyue/monster/internal/sms/store"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// IBiz manages ext-code scenes.
type IBiz interface {
	Create(ctx context.Context, rq *v1.CreateSceneRequest) (*v1.SceneReply, error)
	List(ctx context.Context, rq *v1.ListSceneRequest) (*v1.ListSceneResponse, error)
}

type sceneBiz struct {
	ds store.IStore
}

var _ IBiz = (*sceneBiz)(nil)

// New creates a scene business instance.
func New(ds store.IStore) *sceneBiz {
	return &sceneBiz{ds: ds}
}
