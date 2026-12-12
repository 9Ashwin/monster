package interaction

import (
	"context"

	"github.com/ashwinyue/monster/internal/sms/writer"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// IBiz defines methods used to handle uplink message requests.
type IBiz interface {
	AILIYUNUplink(ctx context.Context, rq *v1.AILIYUNUplinkListRequest) error
}

// interactionBiz forwards uplink messages to the queue.
type interactionBiz struct {
	logger *writer.Writer
}

var _ IBiz = (*interactionBiz)(nil)

// New returns a new instance of interactionBiz.
func New(logger *writer.Writer) *interactionBiz {
	return &interactionBiz{logger: logger}
}
