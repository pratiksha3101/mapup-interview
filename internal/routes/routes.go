package routes

import (
	"github.com/gin-gonic/gin"
	"mapup-interview/internal/handlers"
)

func RegisterRoutes(r *gin.Engine) {
	r.POST("/locations", handlers.AddLocation)
	r.GET("/locations/:category", handlers.GetLocationsByCategory)
	r.POST("/search", handlers.SearchNearby)
	r.POST("/trip-cost/:location_id", handlers.GetTripCost)
}
