package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/zrtgzrtg/go-crud/controllers"
)

func SetupRoutes(router *gin.Engine) {
	router.POST("/items", controllers.CreateItem)
	router.GET("/items", controllers.GetItems)
}
