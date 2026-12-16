package models

import (
	"time"
)

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Surname   string    `json:"surname"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateUserInput struct {
	Name    string `json:"name"    binding:"required,max=100"`
	Surname string `json:"surname" binding:"required,max=100"`
	Email   string `json:"email"   binding:"required,email,max=100"`
}
