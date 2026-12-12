package user

import (
	"github.com/asaskevich/govalidator"
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/usercenter/v1"
)

// Update handles the updating of a user's information.
func (b *Controller) Update(c *gin.Context) {
	var r v1.UpdateUserRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}
	if ok, err := govalidator.ValidateStruct(r); !ok {
		core.WriteResponse(c, errno.ErrInvalidParameter.WithMessage("%s", err), nil)
		return
	}

	if _, err := b.svc.Update(c, &r); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}

	core.WriteResponse(c, nil, nil)
}
