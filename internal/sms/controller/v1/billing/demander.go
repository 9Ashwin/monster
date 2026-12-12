package billing

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/internal/pkg/core"
	"github.com/ashwinyue/monster/internal/pkg/errno"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// CreateDemander creates a billing cost center.
func (b *Controller) CreateDemander(c *gin.Context) {
	var r v1.CreateDemanderRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	reply, err := b.svc.CreateDemander(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, reply)
}

// ListDemanders returns a page of cost centers.
func (b *Controller) ListDemanders(c *gin.Context) {
	var r v1.ListDemanderRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	reply, err := b.svc.ListDemanders(c, &r)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, reply)
}

// UpdateDemander updates a cost center.
func (b *Controller) UpdateDemander(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		core.WriteResponse(c, errno.ErrInvalidParameter, nil)
		return
	}

	var r v1.UpdateDemanderRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		core.WriteResponse(c, errno.ErrBind, nil)
		return
	}

	if err := b.svc.UpdateDemander(c, id, &r); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, nil)
}

// DeleteDemander removes a cost center.
func (b *Controller) DeleteDemander(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		core.WriteResponse(c, errno.ErrInvalidParameter, nil)
		return
	}

	if err := b.svc.DeleteDemander(c, id); err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, nil)
}
