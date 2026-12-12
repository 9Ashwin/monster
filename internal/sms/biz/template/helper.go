package template

import (
	"github.com/ashwinyue/monster/internal/sms/model"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// toTemplateReply maps a template row to its API representation.
func toTemplateReply(tm *model.TemplateM) *v1.TemplateReply {
	return &v1.TemplateReply{
		TemplateName:       tm.TemplateName,
		Content:            tm.Content,
		TemplateType:       tm.Type,
		Brand:              tm.Brand,
		Providers:          tm.Providers,
		Provider:           tm.Provider,
		TokenId:            tm.TokenID,
		TemplateCode:       tm.TemplateCode,
		Sign:               tm.Sign,
		UserId:             tm.UserID,
		ExtCode:            tm.ExtCode,
		DemanderId:         tm.DemanderID,
		MarketingProgramId: tm.MarketingProgramID,
		MessageType:        tm.MessageType,
		Status:             tm.Status,
		Region:             tm.Region,
		CreatedAt:          tm.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:          tm.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
