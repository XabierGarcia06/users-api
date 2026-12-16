package routes

import (
	"github.com/gin-gonic/gin"

	"usersApi/internal/controllers"
)

func Register(router *gin.Engine, controller *controllers.UserController) {
	router.GET("/users", controller.GetUsers)
	router.GET("/users/:id", controller.GetUserByID)
	router.POST("/users", controller.CreateUser)
	router.PUT("/users/:id", controller.UpdateUser)
	router.DELETE("/users/:id", controller.DeleteUser)
}
