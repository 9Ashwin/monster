package template

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/gin-gonic/gin"
)

func (b *Controller) List(c *gin.Context) {

	var r v1.ListTemplateRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		core.WriteResponse(c, err, nil)
	}

	template, err := b.svc.ListTemplate(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)

	}
	core.WriteResponse(c, nil, template)

}
