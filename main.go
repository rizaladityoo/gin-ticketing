package main

import (
	"gin-ticketing/config"
	"gin-ticketing/handler"
	"gin-ticketing/middleware"
	"gin-ticketing/model"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	model.MigrateUser()

	r := gin.Default()

	r.POST("/login", handler.Login)

	api := r.Group("/api")
	api.Use(middleware.JWTAuthMiddleware())
	{
		api.GET("/protected", handler.ProtectedEndpoint)
		api.POST("/showtimes", handler.CreateShowtime)
		api.GET("/showtimes", handler.GetAllShowtimes)
		api.GET("/showtimes/:id", handler.GetShowtimeByID)
		api.PUT("/showtimes/:id", handler.UpdateShowtime)
		api.DELETE("/showtimes/:id", handler.DeleteShowtime)
	}

	r.Run(":8080")
}
