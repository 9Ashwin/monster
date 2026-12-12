package provider

import (
	"context"
	"uuid"

	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/pkg/desensitize"
	"github.com/ashwinyue/monster/pkg/log"
)

// DummyProvider is a fake provider used for local demos and tests.
type DummyProvider struct {
	typ types.ProviderType
}

// NewDummyProvider returns a provider that simulates a successful delivery.
func NewDummyProvider(typ types.ProviderType) *DummyProvider {
	return &DummyProvider{typ: typ}
}

func (p *DummyProvider) Type() types.ProviderType {
	return p.typ
}

// Send records a simulated delivery and returns a message id so delivery
// reports can be exercised end to end.
func (p *DummyProvider) Send(ctx context.Context, request *types.TemplateMsgRequest) (TemplateMsgResponse, error) {
	log.C(ctx).Infof("Simulating message send via DummyProvider to %s", desensitize.Phone(request.PhoneNumber))

	return TemplateMsgResponse{
		Code:    "OK",
		Message: "dummy delivered",
		BizId:   uuid.New().String(),
	}, nil
}
