package message

import (
	"errors"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/observability"
)

// observeSMS classifies the outcome of an SMS operation for metrics. Rate-limit
// rejections are counted per rule so dashboards can show which limit fired.
func observeSMS(operation string, err error) {
	switch {
	case err == nil:
		observability.ObserveSMS(operation, "ok")
	case errors.Is(err, errno.ErrMobileCount):
		observability.ObserveRateLimit("mobile_count")
		observability.ObserveSMS(operation, "rejected")
	case errors.Is(err, errno.ErrTemplateCount):
		observability.ObserveRateLimit("template_count")
		observability.ObserveSMS(operation, "rejected")
	case errors.Is(err, errno.ErrTimestampCount):
		observability.ObserveRateLimit("time_interval")
		observability.ObserveSMS(operation, "rejected")
	case errors.Is(err, errno.ErrVerifyCodeNotFound),
		errors.Is(err, errno.ErrVerifyCodeIncorrect),
		errors.Is(err, errno.ErrVerifyCodeTooManyTries),
		errors.Is(err, errno.ErrBind),
		errors.Is(err, errno.ErrInvalidParameter):
		observability.ObserveSMS(operation, "rejected")
	default:
		observability.ObserveSMS(operation, "error")
	}
}
