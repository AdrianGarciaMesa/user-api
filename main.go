package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"user-api/controllers"
	"user-api/database"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("could not connect to the database: ", err)
	}

	userController := controllers.NewUserController(db)

	router := gin.Default()

	router.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		c.Next()
	})

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	router.POST("/users", userController.CreateUser)
	router.GET("/users", userController.GetUsers)
	router.GET("/users/:id", userController.GetUser)
	router.PUT("/users/:id", userController.UpdateUser)
	router.DELETE("/users/:id", userController.DeleteUser)

	router.Run(":8080")
}
