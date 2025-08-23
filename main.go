package main

import (
	"github.com/gin-gonic/gin"
	"github.com/zrtgzrtg/go-crud/config"
	"github.com/zrtgzrtg/go-crud/routes"
)

func main() {
	config.ConnectDB()

	r := gin.Default()
	routes.SetupRoutes(r)

	r.Run(":8080")
}
