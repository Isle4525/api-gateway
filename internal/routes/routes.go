package routes

import "net/http"

func RegisterRoutes(mux *http.ServeMux, authHandler http.Handler, workersHandler http.Handler) {
	mux.Handle("/api/auth/", authHandler)
	mux.Handle("/api/workers/", workersHandler)
}
