package main
import (
	"log"
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	
	"usersApi/internal/database"
	"usersApi/internal/config"
	"usersApi/internal/repositories"
	"usersApi/internal/services"
	"usersApi/internal/controllers"
	"usersApi/internal/routes"
	"usersApi/internal/middleware"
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

	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}

	limiter := middleware.NewRateLimiter(rate.Limit(5), 10)
	router.Use(limiter.Middleware())
	router.Use(middleware.MaxBodySize(1 << 20))

	routes.Register(router, controller)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}