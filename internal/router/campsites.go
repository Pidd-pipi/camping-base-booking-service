package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/handler"
	"github.com/ld/campingbase/internal/middleware"
)

func registerCampsiteRoutes(v1 *gin.RouterGroup, h *handler.CampsiteHandler, auth gin.HandlerFunc, adminRoles []constants.UserRole) {
	campsites := v1.Group("/campsites", auth)
	campsites.GET("", h.List)
	campsites.POST("", middleware.RequireRole(adminRoles...), h.Create)
	campsites.PUT("/:id", middleware.RequireRole(adminRoles...), h.Update)
	campsites.DELETE("/:id", middleware.RequireRole(adminRoles...), h.Delete)
	campsites.PUT("/:id/status", middleware.RequireRole(adminRoles...), h.ChangeStatus)
}
