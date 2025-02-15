package usercenter

import (
	"context"
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	mwauth "github.com/ashwinyue/monster/internal/pkg/middleware/auth"
	"github.com/ashwinyue/monster/internal/usercenter/controller/v1/user"
	"github.com/ashwinyue/monster/internal/usercenter/service"
	"github.com/ashwinyue/monster/internal/usercenter/store"
	"github.com/ashwinyue/monster/pkg/auth"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func installRouters(g *gin.Engine, svc *service.UserCenterService) {
	g.NoRoute(func(c *gin.Context) {
		core.WriteResponse(c, errno.ErrPageNotFound, nil)
	})

	// Register pprof routes
	pprof.Register(g)

	authz, err := auth.NewAuthz(store.S.Core(context.Background()))
	if err != nil {
		return
	}

	uc := user.New(svc)
	g.POST("/login", uc.Login)

	v1 := g.Group("/v1")
	{
		userv1 := v1.Group("/user")
		{
			userv1.POST("", uc.Create)
			userv1.PUT(":name/change-password", uc.ChangePassword)
			userv1.Use(mwauth.Authn(), mwauth.Authz(authz))
			userv1.GET(":name", uc.Get)
			userv1.PUT(":name", uc.Update)
			userv1.GET("", uc.List)
			userv1.DELETE(":name", uc.Delete)
		}
	}

}
