package user

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/gin-gonic/gin"
)

// Delete handles the deletion of a user within the context of the Controller.
func (b *Controller) Delete(c *gin.Context) {
	var r v1.DeleteUserRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, err, nil)
	}
	_, err := b.svc.Delete(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)

	}

	_, err = b.svc.Auth.RemoveNamedPolicy("p", r.Username, "", "")
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}

	core.WriteResponse(c, nil, nil)

}
