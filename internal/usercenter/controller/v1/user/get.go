package user

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	v1 "github.com/ashwinyue/monster/pkg/api/usercenter/v1"
)

// Get retrieves a user by the :name path parameter.
func (b *Controller) Get(c *gin.Context) {
	r := v1.GetUserRequest{Username: c.Param("name")}

	resp, err := b.svc.Get(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}

	core.WriteResponse(c, nil, resp)
}
