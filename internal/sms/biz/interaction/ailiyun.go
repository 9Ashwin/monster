package interaction

import (
	"context"
	"strconv"

	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"

	"github.com/ashwinyue/monster/internal/sms/types"
)

// AILIYUNUplink forwards uplink messages received from AILIYUN to the queue.
func (b *interactionBiz) AILIYUNUplink(ctx context.Context, rq *v1.AILIYUNUplinkListRequest) error {
	for _, item := range rq.AILIYUNCallbackList {
		msg := types.UplinkMsgRequest{
			PhoneNumber: item.PhoneNumber,
			SendTime:    item.SendTime,
			Content:     item.Content,
			SignName:    item.SignName,
			DestCode:    item.DestCode,
			RequestId:   item.RequestId,
		}
		if seq, err := strconv.ParseInt(item.SequenceId, 10, 64); err == nil {
			msg.SequenceId = seq
		}
		if err := b.logger.WriteUplinkMessage(ctx, &msg); err != nil {
			return err
		}
	}

	return nil
}
