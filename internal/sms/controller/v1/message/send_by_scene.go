package message

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// SendByScene sends a template message through a scene.
func (b *Controller) SendByScene(c *gin.Context) {
	var r v1.SendBySceneRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	err := b.svc.SendMessageByScene(c, &r)
	observeSMS("send_scene", err)
	if err != nil {
		httpStatus, code, message := errno.Decode(err)
		core.WriteResponse(c, &errno.Errno{HTTP: httpStatus, Code: code, Message: message}, nil)
		return
	}
	core.WriteResponse(c, errno.SmsSuccess, nil)
}
