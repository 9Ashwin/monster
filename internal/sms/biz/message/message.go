package message

import (
	"context"
	"strings"

	"github.com/redis/go-redis/v9"

	"github.com/ashwinyue/monster/internal/sms/checker"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/writer"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/idempotent"
)

// IBiz defines methods used to handle message-related functions.
type IBiz interface {
	Send(ctx context.Context, rq *v1.SendMessageRequest) error
	SendByScene(ctx context.Context, rq *v1.SendBySceneRequest) error
	CodeVerify(ctx context.Context, rq *v1.VerifyCodeRequest) error
	AILIYUNReport(ctx context.Context, rq *v1.AILIYUNReportListRequest) error
	Report(ctx context.Context, rq *v1.MessageReportRequest) error
	History(ctx context.Context, rq *v1.ListHistoryRequest) (*v1.ListHistoryResponse, error)
}

// messageBiz struct implements the IBiz interface.
type messageBiz struct {
	ds          store.IStore
	logger      *writer.Writer
	rds         *redis.Client
	rule        *checker.RuleFactory
	idt         *idempotent.Idempotent
	reachStatus map[string]struct{}
}

var _ IBiz = (*messageBiz)(nil)

// New returns a new instance of messageBiz.
func New(ds store.IStore, logger *writer.Writer, rds *redis.Client, idt *idempotent.Idempotent, rule *checker.RuleFactory, reachStatus []string) *messageBiz {
	if rule == nil {
		panic("message: nil rule factory")
	}

	reach := make(map[string]struct{}, len(reachStatus))
	for _, status := range reachStatus {
		reach[strings.ToUpper(strings.TrimSpace(status))] = struct{}{}
	}

	return &messageBiz{ds: ds, logger: logger, rds: rds, idt: idt, rule: rule, reachStatus: reach}
}
