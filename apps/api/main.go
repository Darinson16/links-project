package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Darinson16/links_project/apps/api/config"
	v1_handlers "github.com/Darinson16/links_project/apps/api/handlers/v1"
	"github.com/Darinson16/links_project/apps/api/repository"
	"github.com/Darinson16/links_project/apps/api/route"
	"github.com/Darinson16/links_project/apps/api/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: could not load .env file, relying on environment variables:", err)
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID) // important for rate limiting
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer) // recover from crashes
	router.Use(middleware.Timeout(60 * time.Second))
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"https://*", "http://*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
	}))

	db := config.Connection()

	categoryRepo := repository.NewCategoriesRepository(db)
	linkRepo := repository.NewLinksRepository(db)

	categoryService := service.NewCategoriesService(categoryRepo)
	linkService := service.NewLinksService(linkRepo)

	categoryHandler := v1_handlers.NewCategoriesHandler(categoryService)
	linkHandler := v1_handlers.NewLinksHandler(linkService)

	route.RegisterRoutes(router, &route.ContainerHandlers{
		CategoriesHandler: categoryHandler,
		LinksHandler:      linkHandler,
	})

	http.ListenAndServe(":8080", router)
}
