package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/dto"
	"github.com/ld/campingbase/internal/middleware"
	"github.com/ld/campingbase/internal/service"
	"github.com/ld/campingbase/internal/util"
)

// ActivityHandler 活动接口处理器。
type ActivityHandler struct {
	activitySvc service.ActivityService
}

// NewActivityHandler 构造活动处理器。
func NewActivityHandler(activitySvc service.ActivityService) *ActivityHandler {
	return &ActivityHandler{activitySvc: activitySvc}
}

func (h *ActivityHandler) Create(c *gin.Context) {
	var req dto.ActivityCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	activity, err := h.activitySvc.Create(req.Name, req.ActivityType, req.Location, req.Capacity, req.Fee, req.StartTime, req.EndTime, req.Description)
	if err != nil {
		c.Error(fmt.Errorf("handler create activity: %w", err))
		return
	}
	util.OK(c, activity)
}

func (h *ActivityHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的活动ID", err))
		return
	}
	var req dto.ActivityUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	activity, err := h.activitySvc.Update(uint(id), req.Name, req.ActivityType, req.Location, req.Capacity, req.Fee, req.StartTime, req.EndTime, req.Status, req.Description)
	if err != nil {
		c.Error(fmt.Errorf("handler update activity: %w", err))
		return
	}
	util.OK(c, activity)
}

func (h *ActivityHandler) List(c *gin.Context) {
	var q dto.ListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	q.Normalize()
	list, total, err := h.activitySvc.List(q.Page, q.PageSize)
	if err != nil {
		c.Error(fmt.Errorf("handler list activities: %w", err))
		return
	}
	util.OK(c, gin.H{"list": list, "total": total, "page": q.Page, "page_size": q.PageSize})
}

func (h *ActivityHandler) Register(c *gin.Context) {
	claims, err := middleware.CurrentUser(c)
	if err != nil {
		c.Error(util.Unauthorized(constants.MsgUnauthorized, err))
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的活动ID", err))
		return
	}
	reg, err := h.activitySvc.Register(claims.UserID, uint(id))
	if err != nil {
		c.Error(fmt.Errorf("handler register activity: %w", err))
		return
	}
	util.OKMessage(c, constants.MsgRegistrationSuccess, reg)
}

func (h *ActivityHandler) CancelRegistration(c *gin.Context) {
	claims, err := middleware.CurrentUser(c)
	if err != nil {
		c.Error(util.Unauthorized(constants.MsgUnauthorized, err))
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的活动ID", err))
		return
	}
	reg, err := h.activitySvc.CancelRegistration(claims.UserID, uint(id))
	if err != nil {
		c.Error(fmt.Errorf("handler cancel registration: %w", err))
		return
	}
	util.OK(c, reg)
}

func (h *ActivityHandler) Registrations(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的活动ID", err))
		return
	}
	var q dto.ListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	q.Normalize()
	list, total, err := h.activitySvc.ListRegistrations(uint(id), q.Page, q.PageSize)
	if err != nil {
		c.Error(fmt.Errorf("handler list registrations: %w", err))
		return
	}
	util.OK(c, gin.H{"list": list, "total": total, "page": q.Page, "page_size": q.PageSize})
}
