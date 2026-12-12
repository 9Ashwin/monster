package user

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	v1 "github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// Delete removes a user and the policy that grants them access to their record.
func (b *Controller) Delete(c *gin.Context) {
	r := v1.DeleteUserRequest{Username: c.Param("name")}

	if _, err := b.svc.Delete(c, &r); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}

	if _, err := b.svc.Auth.RemoveNamedPolicy("p", r.Username, "/v1/user/"+r.Username, defaultMethods); err != nil {
		// The user is gone; a stale policy is logged but not fatal.
		log.C(c).Errorw(err, "delete: remove policy", "username", r.Username)
	}

	core.WriteResponse(c, nil, nil)
}
