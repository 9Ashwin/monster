package core

import (
	"github.com/ashwinyue/monster/internal/pkg/errno"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrResponse defines the response body returned when an error occurs.
type ErrResponse struct {
	// Code is the business error code.
	Code string `json:"code"`

	// Message is the error text safe to show to callers.
	Message string `json:"message"`
}

// WriteResponse writes either an error or response data to the HTTP body.
// WriteResponse uses errno.Decode to extract the business error code and message from err.
func WriteResponse(c *gin.Context, err error, data any) {
	if err != nil {
		hcode, code, message := errno.Decode(err)
		c.JSON(hcode, ErrResponse{
			Code:    code,
			Message: message,
		})

		return
	}

	c.JSON(http.StatusOK, data)
}
