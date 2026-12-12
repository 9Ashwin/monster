package biz

//go:generate mockgen -destination mock_biz.go -package biz github.com/ashwinyue/monster/internal/fakeserver/biz IBiz

import (
	"github.com/redis/go-redis/v9"

	billingbiz "github.com/ashwinyue/monster/internal/sms/biz/billing"
	"github.com/ashwinyue/monster/internal/sms/biz/interaction"
	"github.com/ashwinyue/monster/internal/sms/biz/message"
	"github.com/ashwinyue/monster/internal/sms/biz/scene"
	"github.com/ashwinyue/monster/internal/sms/biz/template"
	"github.com/ashwinyue/monster/internal/sms/checker"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/writer"
	"github.com/ashwinyue/monster/pkg/idempotent"
)

// IBiz defines a set of methods for returning interfaces that the biz struct implements.
type IBiz interface {
	Templates() template.IBiz
	Messages() message.IBiz
	Scenes() scene.IBiz
	Billing() billingbiz.IBiz
	Interaction() interaction.IBiz
}

type biz struct {
	ds          store.IStore
	rds         *redis.Client
	idt         *idempotent.Idempotent
	logger      *writer.Writer
	rule        *checker.RuleFactory
	reachStatus []string
}

// Ensure biz implements IBiz.
var _ IBiz = (*biz)(nil)

// NewBiz returns a pointer to a new instance of the biz struct.
func NewBiz(
	ds store.IStore,
	rds *redis.Client,
	idt *idempotent.Idempotent,
	logger *writer.Writer,
	rule *checker.RuleFactory,
	reachStatus []string,
) *biz {
	return &biz{ds: ds, rds: rds, idt: idt, logger: logger, rule: rule, reachStatus: reachStatus}
}

// Templates returns a template business instance.
func (b *biz) Templates() template.IBiz {
	return template.New(b.ds, b.rds)
}

// Messages returns a message business instance.
func (b *biz) Messages() message.IBiz {
	return message.New(b.ds, b.logger, b.rds, b.idt, b.rule, b.reachStatus)
}

// Scenes returns a scene business instance.
func (b *biz) Scenes() scene.IBiz {
	return scene.New(b.ds)
}

// Billing returns a billing business instance.
func (b *biz) Billing() billingbiz.IBiz {
	return billingbiz.New(b.ds)
}

// Interaction returns an interaction business instance.
func (b *biz) Interaction() interaction.IBiz {
	return interaction.New(b.logger)
}
