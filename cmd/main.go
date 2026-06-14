package main

import (
	"api-golang/internal/application"
	"api-golang/internal/infrastructure/database"
	"api-golang/internal/infrastructure/handlers"
	"api-golang/internal/infrastructure/repository"
	"api-golang/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	db := database.ConnectDB()

	userRepo := &repository.PostgresUserRepository{
		DB: db,
	}

	userService := &application.UserService{
		Repo: userRepo,
	}

	userHandler := &handlers.UserHandler{
		Service: userService,
	}

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
	}))

	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API funcionando",
		})
	})

	router.POST(
		"/register",
		userHandler.Register,
	)

	router.POST(
		"/login",
		userHandler.Login,
	)

	router.Static(
		"/uploads",
		"./uploads",
	)

	router.POST(
		"/upload",
		handlers.UploadFile,
	)

	protected := router.Group("/users")
	protected.Use(
		middleware.AuthMiddleware(),
	)

	{
		protected.GET(
			"/",
			userHandler.GetUsers,
		)

		protected.GET(
			"/:id",
			userHandler.GetUser,
		)

		protected.PUT(
			"/:id",
			userHandler.UpdateUser,
		)

		protected.DELETE(
			"/:id",
			userHandler.DeleteUser,
		)
	}

	router.Run(":8081")
}
