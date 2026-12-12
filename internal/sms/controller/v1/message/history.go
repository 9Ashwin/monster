package message

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// History returns a page of message history.
func (b *Controller) History(c *gin.Context) {
	var r v1.ListHistoryRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	reply, err := b.svc.MessageHistory(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, reply)
}

// Report receives normalized delivery reports from any provider.
func (b *Controller) Report(c *gin.Context) {
	var r v1.MessageReportRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}
	if r.Provider == "" {
		r.Provider = c.Param("provider")
	}
	if r.Provider == "" {
		core.WriteResponse(c, errno.ErrInvalidParameter, nil)
		return
	}

	if err := b.svc.MessageReport(c, &r); err != nil {
		// Providers retry non-2xx responses; acknowledge bad records so one
		// payload cannot pin the report stream.
		core.WriteResponse(c, nil, nil)
		return
	}
	core.WriteResponse(c, errno.SmsSuccess, nil)
}
