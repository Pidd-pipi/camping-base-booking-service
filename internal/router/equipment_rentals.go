package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/handler"
	"github.com/ld/campingbase/internal/middleware"
)

func registerRentalRoutes(v1 *gin.RouterGroup, h *handler.RentalHandler, auth gin.HandlerFunc, customerRoles []constants.UserRole, limiter gin.HandlerFunc) {
	rentals := v1.Group("/rentals", auth)
	rentals.GET("", h.List)
	rentals.POST("", middleware.RequireRole(customerRoles...), limiter, h.Create)
	rentals.POST("/:id/return", h.Return)
	rentals.POST("/:id/damaged", h.MarkDamaged)
}
