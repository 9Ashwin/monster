package message

import (
	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// AILIYUNCallback is a controller for receive uplink messages from Alibaba Cloud.
func (b *Controller) AILIYUNCallback(c *gin.Context) {
	defer core.WriteResponse(c, errno.AiliCloudSuccess, nil)

	var r v1.AILIYUNUplinkListRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		log.C(c).Errorf("Error occurred while binding the request body to the struct. %s", err)
		return
	}

	err := validator.New().Struct(r)
	if err != nil {
		log.C(c).Errorf("Parameter verification failed. %s", err)
		return
	}

	_ = b.svc.AILIYUNUplink(c, &r)

}
