package main

import (
	"log"

	"pos-backend-go/internal/database"
	"pos-backend-go/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	database.Connect()
	r := gin.Default()
	router.SetupPingRouter(r)
	router.SetupStoreRoutes(r)
	r.Run()
}
