package main

import (
	"log"
	"net/http"
	"time"

	customjson "github.com/Darinson16/links_project/apps/api/custom/json"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		customjson.WriteSuccessResponse(w, r, http.StatusOK, "This is a test api to verify everything is working", "all good!")
	})

	http.ListenAndServe(":8080", router)
}
