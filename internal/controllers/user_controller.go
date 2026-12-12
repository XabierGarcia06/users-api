package controllers

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"

	"usersApi/internal/services"
)

type UserController struct {
	service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{service: service}
}

func (ctrl *UserController) GetUsers(c *gin.Context) {
	users, err := ctrl.service.GetAll()
	if err != nil{
		log.Printf("error getting users: %v",err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return 
	}
	c.JSON(http.StatusOK, users)
}