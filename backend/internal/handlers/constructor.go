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

type ConstructorHandler struct {
	db    *sql.DB
	cache *redis.Client
}

func NewConstructorHandler(db *sql.DB, cache *redis.Client) *ConstructorHandler {
	return &ConstructorHandler{
		db:    db,
		cache: cache,
	}
}

// GetConstructors handles GET /races/:id/constructors
func (h *ConstructorHandler) GetConstructors(c *gin.Context) {
	raceID := c.Param("id")
	sessionType := c.DefaultQuery("session", "R")

	logrus.WithFields(logrus.Fields{
		"race_id": raceID,
		"session": sessionType,
	}).Info("Fetching constructors data")

	// Validate race ID
	if _, err := strconv.Atoi(raceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid race ID",
		})
		return
	}

	// Call Python service
	url := fmt.Sprintf("http://localhost:5000/race/%s/constructors?session=%s", raceID, sessionType)
	resp, err := http.Get(url)
	if err != nil {
		logrus.WithError(err).Error("Failed to call Python service")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch constructors data",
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

	logrus.WithField("constructors_count", result["total"]).Info("Successfully fetched constructors data")
	c.JSON(http.StatusOK, result)
}
