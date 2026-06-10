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
	mux := http.NewServeMux()

	authProxy := proxy.NewProxy("http://localhost:8081")
	workersProxy := proxy.NewProxy("http://localhost:8082")

	// Оборачиваем сервис работников проверкой токена
	protectedWorkers := middleware.AuthMiddleware(workersProxy)

	routes.RegisterRoutes(mux, authProxy, protectedWorkers)

	handler := middleware.LoggingMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)

	http.ListenAndServe(":"+port, handler)

}
