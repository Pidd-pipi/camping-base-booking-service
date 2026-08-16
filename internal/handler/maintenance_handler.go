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

// MaintenanceHandler 设施维修接口处理器。
type MaintenanceHandler struct {
	maintenanceSvc service.MaintenanceService
}

// NewMaintenanceHandler 构造设施维修处理器。
func NewMaintenanceHandler(maintenanceSvc service.MaintenanceService) *MaintenanceHandler {
	return &MaintenanceHandler{maintenanceSvc: maintenanceSvc}
}

func (h *MaintenanceHandler) Create(c *gin.Context) {
	var req dto.MaintenanceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	m, err := h.maintenanceSvc.Create(req.CampsiteID, req.Reason, req.StartDate, req.EndDate, req.Remark)
	if err != nil {
		c.Error(fmt.Errorf("handler create maintenance: %w", err))
		return
	}
	util.OK(c, m)
}

func (h *MaintenanceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的维修ID", err))
		return
	}
	var req dto.MaintenanceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	m, err := h.maintenanceSvc.Update(uint(id), req.Reason, req.StartDate, req.EndDate, req.Status, req.Remark)
	if err != nil {
		c.Error(fmt.Errorf("handler update maintenance: %w", err))
		return
	}
	util.OK(c, m)
}

func (h *MaintenanceHandler) List(c *gin.Context) {
	var q dto.ListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	q.Normalize()
	list, total, err := h.maintenanceSvc.List(q.Page, q.PageSize)
	if err != nil {
		c.Error(fmt.Errorf("handler list maintenance: %w", err))
		return
	}
	util.OK(c, gin.H{"list": list, "total": total, "page": q.Page, "page_size": q.PageSize})
}
