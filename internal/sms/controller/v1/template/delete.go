package template

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
)

// Delete removes a template by id.
func (b *Controller) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		core.WriteResponse(c, errno.ErrInvalidParameter, nil)
		return
	}

	if _, err := b.svc.DeleteTemplate(c, id); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, nil)
}
