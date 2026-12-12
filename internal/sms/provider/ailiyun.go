package provider

import (
	"context"
	"fmt"

	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v2/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/pkg/log"
	ailiyunoptions "github.com/ashwinyue/monster/pkg/sdk/ailiyun"
)

// AILIYUNProvider is a struct represents a sms provider.
type AILIYUNProvider struct {
	typ    types.ProviderType
	client *dysmsapi.Client
}

// NewAILIYUNProvider returns a new provider for aili cloud sms.
func NewAILIYUNProvider(typ types.ProviderType, ailiyunSmsOptions *ailiyunoptions.SmsOptions) *AILIYUNProvider {
	client, err := ailiyunSmsOptions.NewSmsClient()
	if err != nil {
		panic("unknown provider")
	}
	return &AILIYUNProvider{
		typ:    typ,
		client: client,
	}
}

func (p *AILIYUNProvider) Type() types.ProviderType {
	return p.typ
}

// Send sends an SMS through Aliyun. It is pure I/O: history recording is owned
// by the consumer so a send attempt is recorded exactly once.
func (p *AILIYUNProvider) Send(ctx context.Context, rq *types.TemplateMsgRequest) (TemplateMsgResponse, error) {
	log.C(ctx).Infof("Sending SMS via AILIYUN to %s", maskPhone(rq.PhoneNumber))

	sendReq := &dysmsapi.SendSmsRequest{
		PhoneNumbers:  new(rq.PhoneNumber),
		SignName:      new(rq.SignName),
		TemplateCode:  new(rq.TemplateCode),
		TemplateParam: new(rq.Content),
	}

	sendResp, err := p.client.SendSms(sendReq)
	if err != nil {
		return TemplateMsgResponse{}, fmt.Errorf("ailiyun: send sms: %w", err)
	}
	if tea.Int32Value(sendResp.StatusCode) != 200 {
		return TemplateMsgResponse{}, fmt.Errorf("ailiyun: non-200 status code: %d", tea.Int32Value(sendResp.StatusCode))
	}
	if sendResp.Body == nil {
		return TemplateMsgResponse{}, fmt.Errorf("ailiyun: empty response body")
	}

	return TemplateMsgResponse{
		Code:      tea.StringValue(sendResp.Body.Code),
		Message:   tea.StringValue(sendResp.Body.Message),
		BizId:     tea.StringValue(sendResp.Body.BizId),
		RequestId: tea.StringValue(sendResp.Body.RequestId),
	}, nil
}

func maskPhone(phone string) string {
	if len(phone) < 8 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}
