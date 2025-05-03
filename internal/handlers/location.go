package handlers

import (
	"github.com/gin-gonic/gin"
	"mapup-interview/internal/config"
	"mapup-interview/internal/models"
	"mapup-interview/pkg/utils"
	"math"
	"net/http"
	"sort"
	"time"
)

// AddLocation handles adding a new location
func AddLocation(c *gin.Context) {
	start := time.Now()

	var loc *models.Location
	if err := c.ShouldBindJSON(&loc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	if err := config.DB.Create(&loc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create location: " + err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": loc.ID, "time_ns": utils.CalculateTimeTaken(start)})
}

// GetLocationsByCategory handles fetching locations by category
func GetLocationsByCategory(c *gin.Context) {
	start := time.Now()

	category := c.Param("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Required param is missing!",
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	var locations []*models.Location

	if err := config.DB.Where("category = ?", category).Find(&locations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch locations: " + err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"locations": locations,
		"time_ns":   utils.CalculateTimeTaken(start),
	})
}

// SearchNearby handles searching for nearby locations within a radius
func SearchNearby(c *gin.Context) {
	start := time.Now()

	type ReqBody struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Category  string  `json:"category"`
		RadiusKm  float64 `json:"radius_km"`
	}

	var req *ReqBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	type Location struct {
		ID        int     `json:"id"`
		Name      string  `json:"name"`
		Address   string  `json:"address"`
		Latitude  float64 `json:"-"` // We don't need these in the response
		Longitude float64 `json:"-"`
		Category  string  `json:"category"`
		Distance  float64 `json:"distance"`
	}

	var locations []*Location

	// Get all locations in the category
	if err := config.DB.
		Table("locations").
		Where("category = ?", req.Category).
		Find(&locations).
		Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database query failed: " + err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	// Filter locations by distance
	var results []*Location
	for _, loc := range locations {
		distance := calculateDistance(
			req.Latitude, req.Longitude,
			loc.Latitude, loc.Longitude,
		)

		// If the distance is within the radius, add it to results
		if distance <= req.RadiusKm {
			loc.Distance = math.Round(distance*100) / 100
			results = append(results, loc)
		}
	}

	// Sort results by distance
	sort.Slice(results, func(i, j int) bool {
		return results[i].Distance < results[j].Distance
	})

	c.JSON(http.StatusOK, gin.H{
		"locations": results,
		"time_ns":   utils.CalculateTimeTaken(start),
	})
}

// calculateDistance calculates the distance between two points using the Haversine formula
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	// Convert degrees to radians
	lat1 = lat1 * math.Pi / 180
	lon1 = lon1 * math.Pi / 180
	lat2 = lat2 * math.Pi / 180
	lon2 = lon2 * math.Pi / 180

	// Haversine formula
	dlon := lon2 - lon1
	dlat := lat2 - lat1
	a := math.Pow(math.Sin(dlat/2), 2) + math.Cos(lat1)*math.Cos(lat2)*math.Pow(math.Sin(dlon/2), 2)
	c := 2 * math.Asin(math.Sqrt(a))

	// Radius of Earth in kilometers
	r := 6371.0

	// Calculate the distance
	return c * r
}
