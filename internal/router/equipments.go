package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/handler"
	"github.com/ld/campingbase/internal/middleware"
)

func registerEquipmentRoutes(v1 *gin.RouterGroup, h *handler.EquipmentHandler, auth gin.HandlerFunc, adminRoles []constants.UserRole) {
	equipments := v1.Group("/equipments", auth)
	equipments.GET("", h.List)
	equipments.POST("", middleware.RequireRole(adminRoles...), h.Create)
	equipments.PUT("/:id", middleware.RequireRole(adminRoles...), h.Update)
	equipments.DELETE("/:id", middleware.RequireRole(adminRoles...), h.Delete)
}
