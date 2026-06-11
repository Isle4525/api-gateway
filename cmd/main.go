package main

import (
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/routes"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	authURL := os.Getenv("AUTH_SERVICE_URL")
	if authURL == "" {
		authURL = "http://localhost:8081"
	}

	workersURL := os.Getenv("WORKERS_SERVICE_URL")
	if workersURL == "" {
		workersURL = "http://localhost:8082"
	}

	mux := http.NewServeMux()

	authProxy := proxy.NewProxy(authURL)
	workersProxy := proxy.NewProxy(workersURL)

	// Оборачиваем сервис работников проверкой токена
	protectedWorkers := middleware.AuthMiddleware(workersProxy)

	routes.RegisterRoutes(mux, authProxy, protectedWorkers)

	handler := middleware.LoggingMiddleware(mux)

	log.Printf("Starting server on port %s", port)

	err := http.ListenAndServe(":"+port, handler)
	if err != nil {
		log.Fatal(err)
	}
}
