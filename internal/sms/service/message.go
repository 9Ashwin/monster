package service

import (
	"context"

	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/desensitize"
	"github.com/ashwinyue/monster/pkg/log"
)

// AILIYUNMessageReport is a method for receive message reports.
// It takes a AILIYUNReportListRequest as input and returns an CommonResponse or an error.
func (s *SmsServerService) AILIYUNMessageReport(ctx context.Context, rq *v1.AILIYUNReportListRequest) error {
	log.C(ctx).Infow("AILIYUNMessageReport function called")
	return s.biz.Messages().AILIYUNReport(ctx, rq)
}

// SendMessage is a method for send a message.
// It takes a SendMessageRequest as input and returns an CommonResponse or an error.
func (s *SmsServerService) SendMessage(ctx context.Context, rq *v1.SendMessageRequest) error {
	log.C(ctx).Infow("SendMessage function called")
	return s.biz.Messages().Send(ctx, rq)
}

// SendMessageByScene sends a message attributed to a scene.
func (s *SmsServerService) SendMessageByScene(ctx context.Context, rq *v1.SendBySceneRequest) error {
	log.C(ctx).Infow("SendMessageByScene function called", "extCode", rq.ExtCode)
	return s.biz.Messages().SendByScene(ctx, rq)
}

// MessageReport receives normalized provider delivery reports.
func (s *SmsServerService) MessageReport(ctx context.Context, rq *v1.MessageReportRequest) error {
	log.C(ctx).Infow("MessageReport function called", "provider", rq.Provider)
	return s.biz.Messages().Report(ctx, rq)
}

// MessageHistory returns a page of message history.
//
// PII is masked unless the caller explicitly asks to reveal it and the service
// allows that. Verification codes embedded in content are always masked.
func (s *SmsServerService) MessageHistory(ctx context.Context, rq *v1.ListHistoryRequest) (*v1.ListHistoryResponse, error) {
	log.C(ctx).Infow("MessageHistory function called")
	reply, err := s.biz.Messages().History(ctx, rq)
	if err != nil {
		return nil, err
	}

	if rq.Reveal && s.revealHistory {
		return reply, nil
	}
	for _, item := range reply.Histories {
		item.Mobile = desensitize.Phone(item.Mobile)
		item.Content = desensitize.Content(item.Content)
	}
	return reply, nil
}

// CodeVerify is a method for verify a verification code from message.
// It takes a VerifyCodeRequest as input and returns an CommonResponse or an error.
func (s *SmsServerService) CodeVerify(ctx context.Context, rq *v1.VerifyCodeRequest) error {
	log.C(ctx).Infow("CodeVerify function called")
	return s.biz.Messages().CodeVerify(ctx, rq)
}
