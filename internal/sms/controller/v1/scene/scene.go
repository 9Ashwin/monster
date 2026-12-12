package scene

import "github.com/ashwinyue/monster/internal/sms/service"

// Controller handles scene requests.
type Controller struct {
	svc *service.SmsServerService
}

// New creates a scene controller.
func New(svc *service.SmsServerService) *Controller {
	return &Controller{svc: svc}
}
