package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Print("Hello")
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: could not load .env file, relying on environment variables:", err)
	}

	http.ListenAndServe(":8080", nil)
}
