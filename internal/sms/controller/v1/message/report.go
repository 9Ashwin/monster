package message

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/gin-gonic/gin"
)

// AiliReport handles the request for aili cloud message reports.
func (b *Controller) AiliReport(c *gin.Context) {
	defer core.WriteResponse(c, errno.AiliCloudSuccess, nil)

	var r v1.AILIYUNReportListRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		log.C(c).Errorf("Error occurred while binding the request body to the struct: %v", err)
	}
	err := b.svc.AILIYUNMessageReport(c, &r)
	if err != nil {
		log.C(c).Errorf("Error occurred while processing AILIYUNMessageReport: %v", err)
	}

}
