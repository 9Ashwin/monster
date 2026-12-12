package usercenter

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	mwauth "github.com/ashwinyue/monster/internal/pkg/middleware/auth"
	"github.com/ashwinyue/monster/internal/usercenter/controller/v1/user"
	"github.com/ashwinyue/monster/internal/usercenter/service"
	"github.com/ashwinyue/monster/pkg/auth"
	"github.com/ashwinyue/monster/pkg/token"
)

func installRouters(g *gin.Engine, svc *service.UserCenterService, authz *auth.Authz, tk *token.Token) {
	g.NoRoute(func(c *gin.Context) {
		core.WriteResponse(c, errno.ErrPageNotFound, nil)
	})

	uc := user.New(svc)
	g.POST("/login", uc.Login)

	v1 := g.Group("/v1")
	{
		userv1 := v1.Group("/user")
		{
			userv1.POST("", uc.Create)
			userv1.PUT("/:name/change-password", uc.ChangePassword)
			userv1.Use(mwauth.Authn(tk), mwauth.Authz(authz))
			userv1.GET("/:name", uc.Get)
			userv1.PUT("/:name", uc.Update)
			userv1.GET("", uc.List)
			userv1.DELETE("/:name", uc.Delete)
		}
	}
}
