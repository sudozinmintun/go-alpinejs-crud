package main

import (
	"time"
	"todo/config"
	"todo/controller"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	config.ConnectDatabase()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:5500"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/posts", controller.GetPosts)
	router.POST("/posts", controller.CreatePost)
	router.DELETE("/posts/:id", controller.DeletePost)
	router.PUT("/posts/:id", controller.UpdatePost)
	router.GET("/posts/:id", controller.FindByIDPost)

	router.Run(":8080")
}
