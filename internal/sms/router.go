package sms

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/client/usercenter"
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/controller/v1/billing"
	"github.com/ashwinyue/monster/internal/sms/controller/v1/message"
	"github.com/ashwinyue/monster/internal/sms/controller/v1/scene"
	"github.com/ashwinyue/monster/internal/sms/controller/v1/template"
	mw "github.com/ashwinyue/monster/internal/sms/middleware/auth"
	"github.com/ashwinyue/monster/internal/sms/service"
)

func installRouters(g *gin.Engine, svc *service.SmsServerService, authProvider usercenter.Interface) {
	// Register the 404 handler.
	g.NoRoute(func(c *gin.Context) {
		core.WriteResponse(c, errno.ErrPageNotFound, nil)
	})

	sceneCtl := scene.New(svc)
	billingCtl := billing.New(svc)
	msgCtl := message.New(svc)

	// Root-level scene endpoint kept compatible with the batch service's
	// POST /scene contract. It is intentionally unauthenticated like the
	// original gateway endpoint.
	g.POST("/scene", sceneCtl.Create)

	v1 := g.Group("/v1")
	{
		templatev1 := v1.Group("/template", mw.BasicAuth(authProvider))
		{
			tl := template.New(svc)
			templatev1.POST("", tl.Create)
			templatev1.PUT("/:id", tl.Update)
			templatev1.GET("/:id", tl.Get)
			templatev1.GET("", tl.List)
			templatev1.DELETE("/:id", tl.Delete)
		}

		scenev1 := v1.Group("/scene", mw.BasicAuth(authProvider))
		{
			scenev1.POST("", sceneCtl.Create)
			scenev1.GET("", sceneCtl.List)
		}

		msgv1 := v1.Group("/message")
		{
			msgv1.POST("/send", msgCtl.Send)
			msgv1.POST("/verify", msgCtl.CodeVerify)
			msgv1.POST("/scene", msgCtl.SendByScene)
			msgv1.GET("/history", mw.BasicAuth(authProvider), msgCtl.History)

			msgv1.POST("/report/ailiyun", msgCtl.AiliReport)
			msgv1.POST("/report/:provider", msgCtl.Report)
			msgv1.POST("/interaction/ailiyun", msgCtl.AILIYUNCallback)
		}

		billingv1 := v1.Group("/billing", mw.BasicAuth(authProvider))
		{
			billingv1.POST("/demander", billingCtl.CreateDemander)
			billingv1.GET("/demander", billingCtl.ListDemanders)
			billingv1.PUT("/demander/:id", billingCtl.UpdateDemander)
			billingv1.DELETE("/demander/:id", billingCtl.DeleteDemander)
			billingv1.GET("/report", billingCtl.ListReports)
			billingv1.GET("/report/detail", billingCtl.ListReportDetails)
			billingv1.POST("/report/rebuild", billingCtl.RebuildReport)
		}
	}
}
