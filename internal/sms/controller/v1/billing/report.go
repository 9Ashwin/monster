package billing

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// ListReports returns monthly billing reports.
func (b *Controller) ListReports(c *gin.Context) {
	var r v1.ReportQuery
	if err := c.ShouldBindQuery(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	reply, err := b.svc.ListReports(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, reply)
}

// ListReportDetails returns daily billing details.
func (b *Controller) ListReportDetails(c *gin.Context) {
	var r v1.ReportQuery
	if err := c.ShouldBindQuery(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	reply, err := b.svc.ListReportDetails(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, reply)
}

// RebuildReport recomputes billing aggregates.
func (b *Controller) RebuildReport(c *gin.Context) {
	var r v1.RebuildReportRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	if err := b.svc.RebuildReport(c, &r); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, nil)
}
