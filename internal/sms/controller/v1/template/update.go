package template

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// Update updates a template by id.
func (b *Controller) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		core.WriteResponse(c, errno.ErrInvalidParameter, nil)
		return
	}

	var r v1.UpdateTemplateRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	if _, err := b.svc.UpdateTemplate(c, id, &r); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, nil)
}
