package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type RaceHandler struct {
	db    *sql.DB
	cache *redis.Client
}

func NewRaceHandler(db *sql.DB, cache *redis.Client) *RaceHandler {
	return &RaceHandler{
		db:    db,
		cache: cache,
	}
}

// GetRaces handles GET /races
func (h *RaceHandler) GetRaces(c *gin.Context) {
	logrus.Info("Fetching races from Python service")

	// Call Python service
	resp, err := http.Get("http://localhost:5000/races")
	if err != nil {
		logrus.WithError(err).Error("Failed to call Python service")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch races data",
			"details": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logrus.WithField("status", resp.StatusCode).Error("Python service returned error")
		c.JSON(resp.StatusCode, gin.H{
			"error":  "Python service error",
			"status": resp.StatusCode,
		})
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.WithError(err).Error("Failed to read response body")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response",
		})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logrus.WithError(err).Error("Failed to parse JSON response")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse response",
		})
		return
	}

	logrus.WithField("races_count", len(result["races"].([]interface{}))).Info("Successfully fetched races")
	c.JSON(http.StatusOK, result)
}

// GetRaceOverview handles GET /races/:id/overview
func (h *RaceHandler) GetRaceOverview(c *gin.Context) {
	raceID := c.Param("id")
	sessionType := c.DefaultQuery("session", "R")

	logrus.WithFields(logrus.Fields{
		"race_id": raceID,
		"session": sessionType,
	}).Info("Fetching race overview")

	// Validate race ID
	if _, err := strconv.Atoi(raceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid race ID",
		})
		return
	}

	// Call Python service
	url := fmt.Sprintf("http://localhost:5000/race/%s/overview?session=%s", raceID, sessionType)
	resp, err := http.Get(url)
	if err != nil {
		logrus.WithError(err).Error("Failed to call Python service")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch race overview",
			"details": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.WithError(err).Error("Failed to read response body")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response",
		})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logrus.WithError(err).Error("Failed to parse JSON response")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse response",
		})
		return
	}

	if resp.StatusCode != http.StatusOK {
		logrus.WithField("status", resp.StatusCode).Error("Python service returned error")
		c.JSON(resp.StatusCode, result)
		return
	}

	logrus.WithField("race_name", result["name"]).Info("Successfully fetched race overview")
	c.JSON(http.StatusOK, result)
}

// GetLapTimes handles GET /races/:id/laptimes
func (h *RaceHandler) GetLapTimes(c *gin.Context) {
	raceID := c.Param("id")
	sessionType := c.DefaultQuery("session", "R")
	drivers := c.Query("drivers")

	logrus.WithFields(logrus.Fields{
		"race_id": raceID,
		"session": sessionType,
		"drivers": drivers,
	}).Info("Fetching lap times")

	// Validate race ID
	if _, err := strconv.Atoi(raceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid race ID",
		})
		return
	}

	// Build URL with query parameters
	url := fmt.Sprintf("http://localhost:5000/race/%s/laptimes?session=%s", raceID, sessionType)
	if drivers != "" {
		url += "&drivers=" + drivers
	}

	resp, err := http.Get(url)
	if err != nil {
		logrus.WithError(err).Error("Failed to call Python service")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch lap times",
			"details": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.WithError(err).Error("Failed to read response body")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response",
		})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logrus.WithError(err).Error("Failed to parse JSON response")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse response",
		})
		return
	}

	if resp.StatusCode != http.StatusOK {
		logrus.WithField("status", resp.StatusCode).Error("Python service returned error")
		c.JSON(resp.StatusCode, result)
		return
	}

	logrus.WithField("laptimes_count", result["total"]).Info("Successfully fetched lap times")
	c.JSON(http.StatusOK, result)
}

// GetTelemetry handles GET /races/:id/telemetry
func (h *RaceHandler) GetTelemetry(c *gin.Context) {
	raceID := c.Param("id")
	sessionType := c.DefaultQuery("session", "R")
	driver := c.DefaultQuery("driver", "VER")
	lap := c.DefaultQuery("lap", "1")

	logrus.WithFields(logrus.Fields{
		"race_id": raceID,
		"session": sessionType,
		"driver":  driver,
		"lap":     lap,
	}).Info("Fetching telemetry data")

	// Validate race ID
	if _, err := strconv.Atoi(raceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid race ID",
		})
		return
	}

	// Validate lap number
	if _, err := strconv.Atoi(lap); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid lap number",
		})
		return
	}

	// Build URL with query parameters
	url := fmt.Sprintf("http://localhost:5000/race/%s/telemetry?session=%s&driver=%s&lap=%s",
		raceID, sessionType, driver, lap)

	resp, err := http.Get(url)
	if err != nil {
		logrus.WithError(err).Error("Failed to call Python service")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch telemetry data",
			"details": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.WithError(err).Error("Failed to read response body")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response",
		})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logrus.WithError(err).Error("Failed to parse JSON response")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse response",
		})
		return
	}

	if resp.StatusCode != http.StatusOK {
		logrus.WithField("status", resp.StatusCode).Error("Python service returned error")
		c.JSON(resp.StatusCode, result)
		return
	}

	logrus.WithField("telemetry_points", result["total_points"]).Info("Successfully fetched telemetry data")
	c.JSON(http.StatusOK, result)
}
