package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/pkg/token"
)

// Authn returns a middleware that verifies the bearer token and stores the
// username under known.XUsernameKey.
func Authn(tk *token.Token) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, err := tk.ParseRequest(c)
		if err != nil {
			core.WriteResponse(c, errno.ErrTokenInvalid, nil)
			c.Abort()
			return
		}

		c.Set(known.XUsernameKey, username)
		c.Next()
	}
}
