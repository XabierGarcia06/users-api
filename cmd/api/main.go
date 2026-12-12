package main
import (
	"log"
	"github.com/gin-gonic/gin"
	
	"usersApi/internal/database"
	"usersApi/internal/config"
	"usersApi/internal/repositories"
	"usersApi/internal/services"
	"usersApi/internal/controllers"
	"usersApi/internal/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(repo)
	controller := controllers.NewUserController(service)
	router := gin.Default()

	routes.Register(router, controller)

	log.Fatal(router.Run(":8080"))
}