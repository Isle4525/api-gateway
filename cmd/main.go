package main

import (
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/routes"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	authProxy := proxy.NewProxy("http://localhost:8081")
	workersProxy := proxy.NewProxy("http://localhost:8082")

	// Оборачиваем сервис работников проверкой токена
	protectedWorkers := middleware.AuthMiddleware(workersProxy)

	routes.RegisterRoutes(mux, authProxy, protectedWorkers)

	handler := middleware.LoggingMiddleware(mux)

	log.Println("Starting server on port 8080")

	http.ListenAndServe(":8080", handler)

}
