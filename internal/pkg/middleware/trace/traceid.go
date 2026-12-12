package trace

import (
	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TraceID is a Gin middleware that injects a Trace-ID into the context and response of every HTTP request.
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Reuse the incoming Trace-ID header when present, otherwise generate one.
		traceID := c.Request.Header.Get(known.TraceIDKey)

		if traceID == "" {
			traceID = uuid.New().String()
			// Store the Trace-ID in the request header under the Trace-ID key.
			c.Request.Header.Set(known.TraceIDKey, traceID)

		}

		// Store the Trace-ID in the response header under the Trace-ID key.
		c.Writer.Header().Set(known.TraceIDKey, traceID)

		// Store trace.id in gin.Context so later handlers can use it.
		// Use trace.id instead of known.TraceIDKey to stay consistent with other components.
		c.Set("trace.id", traceID)

		_ = log.WithContext(c, "trace.id", traceID)

		c.Next()
	}
}
