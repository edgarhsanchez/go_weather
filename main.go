package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Request and response structures
type WeatherRequest struct {
	Latitude  float64 `json:"latitude" form:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" form:"longitude" binding:"required"`
}

type WeatherResponse struct {
	Forecast        string `json:"forecast"`
	TemperatureType string `json:"temperature_type"`
}

// Simplified weather handler
func getWeather(c *gin.Context) {
	var req WeatherRequest
	
	// Bind query parameters
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request. Please provide latitude and longitude coordinates.",
		})
		return
	}
	
	// Validate coordinates
	if req.Latitude < -90 || req.Latitude > 90 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Latitude must be between -90 and 90 degrees.",
		})
		return
	}
	
	if req.Longitude < -180 || req.Longitude > 180 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Longitude must be between -180 and 180 degrees.",
		})
		return
	}
	
	// Get point metadata
	pointURL := fmt.Sprintf("https://api.weather.gov/points/%.4f,%.4f", req.Latitude, req.Longitude)
	pointReq, _ := http.NewRequest("GET", pointURL, nil)
	pointReq.Header.Set("User-Agent", "go_weather/1.0 (contact@example.com)")
	
	client := &http.Client{}
	pointResp, err := client.Do(pointReq)
	if err != nil {
		log.Printf("Error getting point metadata: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve weather data."})
		return
	}
	defer pointResp.Body.Close()
	
	if pointResp.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve weather data."})
		return
	}
	
	pointBody, _ := io.ReadAll(pointResp.Body)
	var point struct {
		Properties struct {
			Forecast string `json:"forecast"`
		} `json:"properties"`
	}
	json.Unmarshal(pointBody, &point)
	
	// Get forecast data
	forecastReq, _ := http.NewRequest("GET", point.Properties.Forecast, nil)
	forecastReq.Header.Set("User-Agent", "go_weather/1.0 (contact@example.com)")
	
	forecastResp, err := client.Do(forecastReq)
	if err != nil {
		log.Printf("Error getting forecast: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve weather data."})
		return
	}
	defer forecastResp.Body.Close()
	
	if forecastResp.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve weather data."})
		return
	}
	
	forecastBody, _ := io.ReadAll(forecastResp.Body)
	var forecast struct {
		Properties struct {
			Periods []struct {
				Name            string `json:"name"`
				Temperature     int    `json:"temperature"`
				TemperatureUnit string `json:"temperatureUnit"`
				ShortForecast   string `json:"shortForecast"`
			} `json:"periods"`
		} `json:"properties"`
	}
	json.Unmarshal(forecastBody, &forecast)
	
	if len(forecast.Properties.Periods) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No forecast data available."})
		return
	}
	
	// Find today's forecast or use first period
	period := forecast.Properties.Periods[0]
	for _, p := range forecast.Properties.Periods {
		if strings.Contains(p.Name, "Today") || strings.Contains(p.Name, "This") {
			period = p
			break
		}
	}
	
	// Classify temperature
	temp := period.Temperature
	if period.TemperatureUnit == "C" {
		temp = int(float64(temp)*9/5 + 32) // Convert to Fahrenheit
	}
	
	var tempType string
	switch {
	case temp >= 80:
		tempType = "hot"
	case temp <= 50:
		tempType = "cold"
	default:
		tempType = "moderate"
	}
	
	c.JSON(http.StatusOK, WeatherResponse{
		Forecast:        period.ShortForecast,
		TemperatureType: tempType,
	})
}



func main() {
	r := gin.Default()
	
	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})
	
	// Single weather endpoint using GET only
	r.GET("/weather", getWeather)
	
	// Start server
	log.Println("Starting server on port 8080")
	log.Println("Access the API at: http://localhost:8080")
	
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}