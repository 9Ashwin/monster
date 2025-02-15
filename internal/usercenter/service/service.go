package service

import (
	"github.com/ashwinyue/monster/internal/usercenter/biz"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/auth"
)

type UserCenterService struct {
	Auth *auth.Authz
	v1.UnimplementedUserCenterServer
	biz biz.IBiz
}

func NewUserCenterService(biz biz.IBiz, a *auth.Authz) *UserCenterService {
	return &UserCenterService{Auth: a, biz: biz}
}
