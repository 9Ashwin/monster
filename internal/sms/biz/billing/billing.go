package billing

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/sms/store"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// IBiz manages billing cost centers.
type IBiz interface {
	CreateDemander(ctx context.Context, rq *v1.CreateDemanderRequest) (*v1.DemanderReply, error)
	ListDemanders(ctx context.Context, rq *v1.ListDemanderRequest) (*v1.ListDemanderResponse, error)
	UpdateDemander(ctx context.Context, id int64, rq *v1.UpdateDemanderRequest) error
	DeleteDemander(ctx context.Context, id int64) error
}

type billingBiz struct {
	ds store.IStore
}

var _ IBiz = (*billingBiz)(nil)

// New creates a billing business instance.
func New(ds store.IStore) *billingBiz {
	return &billingBiz{ds: ds}
}

func mapError(action string, err error) error {
	return fmt.Errorf("billing: %s: %w", action, err)
}
