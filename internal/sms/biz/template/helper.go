package template

import (
	"github.com/ashwinyue/monster/internal/sms/model"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/jinzhu/copier"
)

// ModelToReply converts a model.UserM to a v1.UserReply. It copies the data from
// userM to user and sets the CreatedAt and UpdatedAt fields to their respective timestamps.
func ModelToReply(userM *model.TemplateM) *v1.CreateTemplateResponse {
	var user v1.CreateTemplateResponse
	_ = copier.Copy(&user, userM)
	return &user
}
