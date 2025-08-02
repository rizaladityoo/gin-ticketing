package model

import (
	"gin-ticketing/config"
	"gorm.io/gorm"
	"time"
)

type Showtime struct {
	gorm.Model
	FilmTitle string    `json:"film_title"`
	Studio    string    `json:"studio"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Date      time.Time `json:"date"`
}

func MigrateShowtime() {
	config.DB.AutoMigrate(&Showtime{})
}
