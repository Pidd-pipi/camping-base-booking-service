package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/handler"
	"github.com/ld/campingbase/internal/middleware"
)

func registerMaintenanceRoutes(v1 *gin.RouterGroup, h *handler.MaintenanceHandler, auth gin.HandlerFunc, adminRoles []constants.UserRole) {
	maintenances := v1.Group("/maintenances", auth)
	maintenances.GET("", middleware.RequireRole(adminRoles...), h.List)
	maintenances.POST("", middleware.RequireRole(adminRoles...), h.Create)
	maintenances.PUT("/:id", middleware.RequireRole(adminRoles...), h.Update)
}
