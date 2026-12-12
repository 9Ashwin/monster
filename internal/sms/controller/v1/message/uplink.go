package message

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// AILIYUNCallback receives uplink messages pushed by Aliyun.
func (b *Controller) AILIYUNCallback(c *gin.Context) {
	var r v1.AILIYUNUplinkListRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		log.C(c).Errorw(err, "uplink: bind request")
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	if err := b.svc.AILIYUNUplink(c, &r); err != nil {
		log.C(c).Errorw(err, "uplink: enqueue messages")
		core.WriteResponse(c, errno.InternalServerError, nil)
		return
	}

	core.WriteResponse(c, errno.AiliCloudSuccess, nil)
}
