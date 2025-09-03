package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/vanturgo16/rental-car-api/controllers"
)

func AuthRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		auth.GET("/users", controllers.GetUsers)
	}
}
