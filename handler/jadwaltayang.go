package handler

import (
	"gin-ticketing/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateShowtime(c *gin.Context) {
	var jadwaltayang model.Showtime
	if err := c.ShouldBindJSON(&jadwaltayangyang); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validasi waktu (opsional)
	if showtime.StartTime.After(showtime.EndTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_time must be before end_time"})
		return
	}

	if err := model.DB.Create(&showtime).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create showtime"})
		return
	}

	c.JSON(http.StatusCreated, showtime)
}

func GetAllShowtimes(c *gin.Context) {
	var showtimes []model.Showtime
	if err := model.DB.Find(&showtimes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve showtimes"})
		return
	}
	c.JSON(http.StatusOK, showtimes)
}

func GetShowtimeByID(c *gin.Context) {
	id := c.Param("id")
	var showtime model.Showtime
	if err := model.DB.First(&showtime, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "showtime not found"})
		return
	}
	c.JSON(http.StatusOK, showtime)
}

func UpdateShowtime(c *gin.Context) {
	id := c.Param("id")
	var showtime model.Showtime
	if err := model.DB.First(&showtime, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "showtime not found"})
		return
	}

	var input model.Showtime
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	showtime.FilmTitle = input.FilmTitle
	showtime.Studio = input.Studio
	showtime.StartTime = input.StartTime
	showtime.EndTime = input.EndTime
	showtime.Date = input.Date

	if err := model.DB.Save(&showtime).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update showtime"})
		return
	}
	c.JSON(http.StatusOK, showtime)
}

func DeleteShowtime(c *gin.Context) {
	id := c.Param("id")
	if err := model.DB.Delete(&model.Showtime{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete showtime"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "showtime deleted"})
}
