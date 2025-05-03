package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"mapup-interview/internal/config"
	"mapup-interview/internal/routes"
)

func main() {
	// load env variables
	config.LoadEnv()

	// initialize and connect to the db
	config.ConnectDB()

	r := gin.Default()
	routes.RegisterRoutes(r)

	log.Printf("Server started on port %s", 8080)
	r.Run() // default on :8080
}
