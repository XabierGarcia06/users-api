package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"

	"usersApi/internal/services"
	"usersApi/internal/models"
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

func (ctrl *UserController) GetUserByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	user, err := ctrl.service.GetByID(id)
	if err != nil{
		switch {
			case errors.Is(err, models.ErrUserNotFound): 
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})

			default:
				log.Printf("error getting users: %v",err) 
				c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	c.JSON(http.StatusOK, user)
}
