package service

import (
	"github.com/ashwinyue/monster/internal/sms/billing"
	"github.com/ashwinyue/monster/internal/sms/biz"
)

// SmsServerService implements the SMS service API and owns the business
// dependencies shared by the HTTP controllers.
type SmsServerService struct {
	biz           biz.IBiz
	billing       *billing.Service
	revealHistory bool
}

// NewSmsServerService creates a service instance.
func NewSmsServerService(biz biz.IBiz, billingService *billing.Service, revealHistory bool) *SmsServerService {
	return &SmsServerService{biz: biz, billing: billingService, revealHistory: revealHistory}
}
