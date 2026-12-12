package message

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/internal/sms/monitor"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"

	// custom gin validators.
	_ "github.com/ashwinyue/monster/pkg/validator"
)

// CodeVerify handles POST /v1/message/verify.
func (b *Controller) CodeVerify(c *gin.Context) {
	start := time.Now().UnixMilli()

	var r v1.VerifyCodeRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	err := b.svc.CodeVerify(c, &r)
	observeSMS("verify", err)
	monitor.GetMonitor().LogKpi(
		"VerifyCode Message",
		c.Request.Header.Get(known.TraceIDKey),
		r.TemplateCode,
		err == nil,
		time.Now().UnixMilli()-start,
	)
	if err != nil {
		httpStatus, code, message := errno.Decode(err)
		core.WriteResponse(c, &errno.Errno{HTTP: httpStatus, Code: code, Message: message}, nil)
		return
	}

	core.WriteResponse(c, errno.SmsSuccess, nil)
}
