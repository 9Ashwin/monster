package user

import (
	"github.com/asaskevich/govalidator"
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

const defaultMethods = "(GET)|(POST)|(PUT)|(DELETE)"

// Create handles user registration.
func (b *Controller) Create(c *gin.Context) {
	var r v1.CreateUserRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}
	if ok, err := govalidator.ValidateStruct(r); !ok {
		core.WriteResponse(c, errno.ErrInvalidParameter.WithMessage("%s", err), nil)
		return
	}

	resp, err := b.svc.Create(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}

	// Grant the new user access to their own record. The object must match the
	// route path (`/v1/user/:name`); registering it under any other path leaves
	// the user unable to read or update their own account.
	if _, err := b.svc.Auth.AddNamedPolicy("p", r.Username, "/v1/user/"+r.Username, defaultMethods); err != nil {
		log.C(c).Errorw(err, "create: grant policy", "username", r.Username)
		core.WriteResponse(c, errno.InternalServerError, nil)
		return
	}

	core.WriteResponse(c, nil, resp)
}
