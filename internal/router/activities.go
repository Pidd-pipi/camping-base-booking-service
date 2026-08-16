package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/handler"
	"github.com/ld/campingbase/internal/middleware"
)

func registerActivityRoutes(v1 *gin.RouterGroup, h *handler.ActivityHandler, auth gin.HandlerFunc, adminRoles, customerRoles []constants.UserRole, limiter gin.HandlerFunc) {
	activities := v1.Group("/activities", auth)
	activities.GET("", h.List)
	activities.POST("", middleware.RequireRole(adminRoles...), h.Create)
	activities.PUT("/:id", middleware.RequireRole(adminRoles...), h.Update)
	activities.POST("/:id/register", middleware.RequireRole(customerRoles...), limiter, h.Register)
	activities.POST("/:id/cancel", middleware.RequireRole(customerRoles...), h.CancelRegistration)
	activities.GET("/:id/registrations", h.Registrations)
}
