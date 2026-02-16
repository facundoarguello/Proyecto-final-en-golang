package main

import (
	"project/final/db"
	"project/final/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	routes.RegisterRouters(server)
	server.Run(":8080")
}
