package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/vanturgo16/rental-car-api/database"
	"github.com/vanturgo16/rental-car-api/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	database.Connect()

	r := gin.Default()
	routes.UserRoutes(r)

	r.Run(":8080")
}
