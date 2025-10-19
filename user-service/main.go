package main

import (
	"log"
	"service-user/database"
	"service-user/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.InitDB()

	router := gin.Default()

	router.POST("/users", handler.CreateUser(db))
	router.GET("/users", handler.GetAllUsers(db))
	router.GET("/users/:id", handler.GetUserByID(db))
	router.GET("/users/filter", handler.GetUserByFilterIds(db))

	log.Println("🚀 User service running on http://localhost:8080")
	router.Run(":8080")
}
