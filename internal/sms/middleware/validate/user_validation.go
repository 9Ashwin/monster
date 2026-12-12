package validate

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/internal/sms/monitor"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/pkg/log"
)

// Validation rejects template lookups for IDs that do not exist, so handlers
// can treat a missing template as a plain not-found error.
//
// It only guards GET requests that actually carry an :id path parameter; list
// requests and every other route pass straight through.
func Validation(ds store.IStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		if c.Request.Method != http.MethodGet || idParam == "" {
			c.Next()
			return
		}

		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			core.WriteResponse(c, errno.ErrInvalidParameter.WithMessage("invalid template id %q", idParam), nil)
			c.Abort()
			return
		}

		start := time.Now().UnixMilli()
		if _, err := ds.Templates().Fetch(c.Request.Context(), map[string]any{"id": id}); err != nil {
			log.C(c).Errorw(err, "template lookup failed", "id", id)
			monitor.GetMonitor().LogTemplateKpi("template",
				c.Request.Header.Get(known.TraceIDKey), false, time.Now().UnixMilli()-start)
			core.WriteResponse(c, errno.ErrTemplateNotFound, nil)
			c.Abort()
			return
		}

		c.Next()
	}
}
