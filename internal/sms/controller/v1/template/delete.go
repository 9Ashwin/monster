package template

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/gin-gonic/gin"
	"strconv"
)

func (b *Controller) Delete(c *gin.Context) {

	i, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	template, err := b.svc.DeleteTemplate(c, i)
	if err != nil {
		core.WriteResponse(c, err, nil)

	}
	core.WriteResponse(c, nil, template)

}
