package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vanturgo16/rental-car-api/database"
	"github.com/vanturgo16/rental-car-api/models"
)

func GetUsers(c *gin.Context) {
	var users []models.User
	database.DB.Find(&users)
	c.JSON(http.StatusOK, users)
}
