package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"log"
	"mapup-interview/internal/config"
	"mapup-interview/internal/models"
	"mapup-interview/pkg/utils"
	"net/http"
	"os"
	"strconv"
	"time"
)

func GetTripCost(c *gin.Context) {
	start := time.Now()

	id, err := strconv.Atoi(c.Param("location_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid location_id",
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	var dst *models.Location
	if err := config.DB.First(&dst, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Destination not found",
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	var body struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	if body.Latitude < -90 || body.Latitude > 90 ||
		body.Longitude < -180 || body.Longitude > 180 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid latitude or longitude",
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	payload, err := buildTollGuruRequestBody(body.Latitude, body.Longitude, dst.Latitude, dst.Longitude)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to prepare request",
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	apiResp, err := callTollGuruAPI(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	fuelCost, tollCost, totalCost, err := extractCosts(apiResp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"time_ns": utils.CalculateTimeTaken(start),
		})
		return
	}

	log.Printf("Fuel Cost: %f, Toll Cost: %f, Total Cost: %f", fuelCost, tollCost, totalCost)
	c.JSON(http.StatusOK, gin.H{
		"total_cost": totalCost,
		"fuel_cost":  fuelCost,
		"toll_cost":  tollCost,
		"time_ns":    utils.CalculateTimeTaken(start),
	})
}

func buildTollGuruRequestBody(fromLat, fromLng, toLat, toLng float64) ([]byte, error) {
	requestBody := map[string]interface{}{
		"from": map[string]interface{}{
			"lat": fromLat,
			"lng": fromLng,
		},
		"to": map[string]interface{}{
			"lat": toLat,
			"lng": toLng,
		},
		"serviceProvider": "here",
		"vehicle": map[string]interface{}{
			"type": "2AxlesAuto",
		},
	}
	return json.Marshal(requestBody)
}

func callTollGuruAPI(payload []byte) ([]byte, error) {
	req, err := http.NewRequest("POST", "https://apis.tollguru.com/toll/v2/origin-destination-waypoints", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", os.Getenv("TOLLGURU_API_KEY"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("TollGuru API call failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		return nil, fmt.Errorf("invalid response content type: %v", resp.Header.Get("Content-Type"))
	}

	return ioutil.ReadAll(resp.Body)
}

func extractCosts(apiResp []byte) (fuelCost, tollCost, totalCost float64, err error) {
	var parsed map[string]interface{}
	if err := json.Unmarshal(apiResp, &parsed); err != nil {
		return 0, 0, 0, fmt.Errorf("failed to parse API response: %v", err)
	}

	routes, ok := parsed["routes"].([]interface{})
	if !ok || len(routes) == 0 {
		return 0, 0, 0, errors.New("routes not found")
	}

	route, ok := routes[0].(map[string]interface{})
	if !ok {
		return 0, 0, 0, errors.New("invalid route structure")
	}

	costs, ok := route["costs"].(map[string]interface{})
	if !ok {
		return 0, 0, 0, errors.New("costs not found in route")
	}

	fuel, _ := costs["fuel"].(float64)
	tag, _ := costs["tag"].(float64)
	cash, _ := costs["cash"].(float64)

	fuelCost = fuel

	// Extract toll cost - prefer tag cost if available (FasTag is commonly used in India)
	if tag > 0 {
		tollCost = tag
	} else {
		tollCost = cash
	}

	totalCost = fuelCost + tollCost
	return fuelCost, tollCost, totalCost, nil
}
