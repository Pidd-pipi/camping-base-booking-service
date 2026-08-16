package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/dto"
	"github.com/ld/campingbase/internal/service"
	"github.com/ld/campingbase/internal/util"
)

// CampsiteHandler 营位接口处理器。
type CampsiteHandler struct {
	campsiteSvc service.CampsiteService
}

// NewCampsiteHandler 构造营位处理器。
func NewCampsiteHandler(campsiteSvc service.CampsiteService) *CampsiteHandler {
	return &CampsiteHandler{campsiteSvc: campsiteSvc}
}

func (h *CampsiteHandler) Create(c *gin.Context) {
	var req dto.CampsiteCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	campsite, err := h.campsiteSvc.Create(req.Name, req.AreaType, req.Area, req.DailyPrice, req.ExtraPersonFee, req.Facilities, req.Photos, req.Description, req.X, req.Y)
	if err != nil {
		c.Error(fmt.Errorf("handler create campsite: %w", err))
		return
	}
	util.OK(c, campsite)
}

func (h *CampsiteHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的营位ID", err))
		return
	}
	var req dto.CampsiteUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	campsite, err := h.campsiteSvc.Update(uint(id), req.Name, req.AreaType, req.Area, req.DailyPrice, req.ExtraPersonFee, req.Facilities, req.Photos, req.Description, req.X, req.Y)
	if err != nil {
		c.Error(fmt.Errorf("handler update campsite: %w", err))
		return
	}
	util.OK(c, campsite)
}

func (h *CampsiteHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的营位ID", err))
		return
	}
	if err := h.campsiteSvc.Delete(uint(id)); err != nil {
		c.Error(fmt.Errorf("handler delete campsite: %w", err))
		return
	}
	util.OKMessage(c, "营位已删除", nil)
}

func (h *CampsiteHandler) List(c *gin.Context) {
	areaType := constants.CampsiteType(c.Query("area_type"))
	status := c.Query("status")
	list, err := h.campsiteSvc.List(areaType, status)
	if err != nil {
		c.Error(fmt.Errorf("handler list campsites: %w", err))
		return
	}
	util.OK(c, list)
}

func (h *CampsiteHandler) ChangeStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的营位ID", err))
		return
	}
	var req dto.CampsiteStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	campsite, err := h.campsiteSvc.ChangeStatus(uint(id), req.Status)
	if err != nil {
		c.Error(fmt.Errorf("handler change campsite status: %w", err))
		return
	}
	util.OK(c, campsite)
}
