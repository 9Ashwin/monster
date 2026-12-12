package message

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// AiliReport handles delivery reports pushed by Aliyun.
func (b *Controller) AiliReport(c *gin.Context) {
	var r v1.AILIYUNReportListRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		log.C(c).Errorf("report: bind request: %v", err)
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	if err := b.svc.AILIYUNMessageReport(c, &r); err != nil {
		// Aliyun retries non-2xx responses; log and acknowledge so one bad
		// record cannot pin the whole report stream.
		log.C(c).Errorw(err, "report: process report")
	}

	core.WriteResponse(c, errno.AiliCloudSuccess, nil)
}
