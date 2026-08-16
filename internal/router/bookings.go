package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/handler"
	"github.com/ld/campingbase/internal/middleware"
)

func registerBookingRoutes(v1 *gin.RouterGroup, h *handler.BookingHandler, auth gin.HandlerFunc, adminRoles []constants.UserRole, limiter gin.HandlerFunc) {
	bookings := v1.Group("/bookings", auth)
	bookings.GET("", h.List)
	bookings.GET("/calendar", h.Calendar)
	bookings.POST("/price", h.CalculatePrice)
	bookings.POST("", limiter, h.Create)
	bookings.POST("/:id/confirm", middleware.RequireRole(adminRoles...), h.Confirm)
	bookings.POST("/:id/check-in", h.CheckIn)
	bookings.POST("/:id/check-out", h.CheckOut)
	bookings.POST("/:id/cancel", h.Cancel)
}
