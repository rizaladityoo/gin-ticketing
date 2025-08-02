package model

import (
	"gin-ticketing/config"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"unique"`
	Password string
}

func MigrateUser() {
	config.DB.AutoMigrate(&User{})
}

func FindUserByUsername(username string) (*User, error) {
	var user User
	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
