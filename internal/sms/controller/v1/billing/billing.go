package billing

import "github.com/ashwinyue/monster/internal/sms/service"

// Controller handles billing requests.
type Controller struct {
	svc *service.SmsServerService
}

// New creates a billing controller.
func New(svc *service.SmsServerService) *Controller {
	return &Controller{svc: svc}
}
