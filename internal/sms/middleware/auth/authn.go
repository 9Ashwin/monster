package auth

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/internal/pkg/middleware/auth"
	jwtutil "github.com/ashwinyue/monster/internal/pkg/util/jwt"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/gin-gonic/gin"
)

// BasicAuth creates a middleware that authenticates requests using the provided AuthProvider.
func BasicAuth(a auth.AuthProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken := jwtutil.TokenFromServerContext(c)

		userID, err := a.Auth(c.Request.Context(), accessToken)
		if err != nil {
			log.C(c).Errorf("Authentication failed: %v", err)
			core.WriteResponse(c, errno.ErrTokenInvalid, nil)
			c.Abort()
			return
		}
		log.C(c).Infof("User authenticated with ID: %s", userID)
		c.Set(known.UsernameKey, userID)
		c.Next()
	}
}
