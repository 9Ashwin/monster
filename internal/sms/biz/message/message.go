package message

import (
	"context"
	"github.com/ashwinyue/monster/internal/pkg/idempotent"
	"github.com/ashwinyue/monster/internal/sms/checker"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/writer"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/redis/go-redis/v9"
)

// IBiz defines methods used to handle message-related functions.
type IBiz interface {
	Send(ctx context.Context, rq *v1.SendMessageRequest) error
	CodeVerify(ctx context.Context, rq *v1.VerifyCodeRequest) error
	AILIYUNReport(ctx context.Context, rq *v1.AILIYUNReportListRequest) error
}

// messageBiz struct implements the IBiz interface.
type messageBiz struct {
	ds     store.IStore
	logger *writer.Writer
	rds    *redis.Client
	rule   *checker.RuleFactory
	idt    *idempotent.Idempotent
}

var _ IBiz = (*messageBiz)(nil)

// New returns a new instance of messageBiz.
func New(ds store.IStore, logger *writer.Writer, rds *redis.Client, idt *idempotent.Idempotent, rule *checker.RuleFactory) *messageBiz {
	if rule == nil {
		panic("message: nil rule factory")
	}
	return &messageBiz{ds: ds, logger: logger, rds: rds, idt: idt, rule: rule}
}
