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

// RentalHandler 装备租赁接口处理器。
type RentalHandler struct {
	rentalSvc service.EquipmentRentalService
}

// NewRentalHandler 构造装备租赁处理器。
func NewRentalHandler(rentalSvc service.EquipmentRentalService) *RentalHandler {
	return &RentalHandler{rentalSvc: rentalSvc}
}

func (h *RentalHandler) Create(c *gin.Context) {
	claims, err := middleware.CurrentUser(c)
	if err != nil {
		c.Error(util.Unauthorized(constants.MsgUnauthorized, err))
		return
	}
	var req dto.RentalCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	rental, err := h.rentalSvc.CreateRental(claims.UserID, req.BookingID, req.EquipmentID, req.Quantity, req.StartDate, req.EndDate)
	if err != nil {
		c.Error(fmt.Errorf("handler create rental: %w", err))
		return
	}
	util.OK(c, rental)
}

func (h *RentalHandler) Return(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的租赁单ID", err))
		return
	}
	var req dto.ReturnRentalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	rental, err := h.rentalSvc.Return(uint(id), req.Note)
	if err != nil {
		c.Error(fmt.Errorf("handler return rental: %w", err))
		return
	}
	util.OKMessage(c, constants.MsgRentalReturnSuccess, rental)
}

func (h *RentalHandler) MarkDamaged(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(util.Validation("无效的租赁单ID", err))
		return
	}
	var req dto.ReturnRentalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	rental, err := h.rentalSvc.MarkDamaged(uint(id), req.Note)
	if err != nil {
		c.Error(fmt.Errorf("handler mark damaged rental: %w", err))
		return
	}
	util.OK(c, rental)
}

func (h *RentalHandler) List(c *gin.Context) {
	claims, err := middleware.CurrentUser(c)
	if err != nil {
		c.Error(util.Unauthorized(constants.MsgUnauthorized, err))
		return
	}
	var q dto.ListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(util.Validation(constants.MsgInvalidRequest, err))
		return
	}
	q.Normalize()
	status := constants.RentalStatus(c.Query("status"))
	list, total, err := h.rentalSvc.List(claims.UserID, q.Page, q.PageSize, status)
	if err != nil {
		c.Error(fmt.Errorf("handler list rentals: %w", err))
		return
	}
	util.OK(c, gin.H{"list": list, "total": total, "page": q.Page, "page_size": q.PageSize})
}
