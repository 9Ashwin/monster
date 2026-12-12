package auth

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/gin-gonic/gin"
)

// Authorizer decides whether a subject may perform an action on an object.
type Authorizer interface {
	Authorize(sub, obj, act string) (bool, error)
}

// Authz is a gin middleware that authorizes requests.
func Authz(a Authorizer) gin.HandlerFunc {
	return func(c *gin.Context) {
		sub := c.GetString(known.XUsernameKey)
		obj := c.Request.URL.Path
		act := c.Request.Method

		log.Debugw("Build authorize context", "sub", sub, "obj", obj, "act", act)
		if allowed, _ := a.Authorize(sub, obj, act); !allowed {
			core.WriteResponse(c, errno.ErrUnauthorized, nil)
			c.Abort()
			return
		}

		c.Next()
	}
}
