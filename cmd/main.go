package main

import (
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/routes"
	"log"
	"net/http"
	"os"
)

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func main() {
	authServiceURL := getEnv("AUTH_SERVICE_URL", "http://auth-service.railway.internal:8081")
	workersServiceURL := getEnv("WORKERS_SERVICE_URL", "http://localhost:8082")
	port := getEnv("PORT", "8080")

	mux := http.NewServeMux()

	authProxy := proxy.NewProxy(authServiceURL)
	workersProxy := proxy.NewProxy(workersServiceURL)

	// Оборачиваем сервис работников проверкой токена
	protectedWorkers := middleware.AuthMiddleware(workersProxy)

	routes.RegisterRoutes(mux, authProxy, protectedWorkers)

	handler := middleware.LoggingMiddleware(mux)

	log.Printf("Starting server on port %s", port)

	http.ListenAndServe(":"+port, handler)

}
