package template

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/gin-gonic/gin"
	// custom gin validators.
	_ "github.com/ashwinyue/monster/pkg/validator"
)

func (b *Controller) Create(c *gin.Context) {
	var r v1.CreateTemplateRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}

	order, err := b.svc.CreateTemplate(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
	}
	core.WriteResponse(c, nil, order)

}
