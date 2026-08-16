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

// EquipmentHandler 装备接口处理器。
type EquipmentHandler struct {
	equipmentSvc service.EquipmentService
}

// NewEquipmentHandler 构造装备处理器。
func NewEquipmentHandler(equipmentSvc service.EquipmentService) *EquipmentHandler {
	return &EquipmentHandler{equipmentSvc: equipmentSvc}
}

func (h *EquipmentHandler) Create(c *gin.Context) {
	var req dto.EquipmentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	equipment, err := h.equipmentSvc.Create(req.Name, req.Category, req.Stock, req.RentalFee, req.Description)
	if err != nil {
		c.Error(fmt.Errorf("handler create equipment: %w", err))
		return
	}
	util.OK(c, equipment)
}

func (h *EquipmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的装备ID", err))
		return
	}
	var req dto.EquipmentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	equipment, err := h.equipmentSvc.Update(uint(id), req.Name, req.Category, req.Stock, req.RentalFee, req.Status, req.Description)
	if err != nil {
		c.Error(fmt.Errorf("handler update equipment: %w", err))
		return
	}
	util.OK(c, equipment)
}

func (h *EquipmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的装备ID", err))
		return
	}
	if err := h.equipmentSvc.Delete(uint(id)); err != nil {
		c.Error(fmt.Errorf("handler delete equipment: %w", err))
		return
	}
	util.OKMessage(c, "装备已删除", nil)
}

func (h *EquipmentHandler) List(c *gin.Context) {
	category := constants.EquipmentCategory(c.Query("category"))
	list, err := h.equipmentSvc.List(category)
	if err != nil {
		c.Error(fmt.Errorf("handler list equipment: %w", err))
		return
	}
	util.OK(c, list)
}
