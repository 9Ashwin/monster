package interaction

import (
	"context"
	"github.com/ashwinyue/monster/internal/sms/types"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/jinzhu/copier"
)

// AILIYUNUplink processes uplink messages received from AILIYUN and logs them.
func (b *interactionBiz) AILIYUNUplink(ctx context.Context, rq *v1.AILIYUNUplinkListRequest) error {
	for _, item := range rq.AILIYUNCallbackList {
		var msgRequest types.UplinkMsgRequest
		_ = copier.Copy(msgRequest, item)
		b.logger.WriteUplinkMessage(ctx, &msgRequest)
	}

	return nil
}
