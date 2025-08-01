package routes

import (
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"github.com/var-code-5/motorq-be/internal/middlewares"
)

func Router() http.Handler {
	r := mux.NewRouter()

	frontendUrl := os.Getenv("FRONTEND_URL")

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", frontendUrl},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Requested-With", "Accept", "Origin"},
		AllowCredentials: true,
		//Debug: true, // Enable for debugging CORS issues
	})

	r.Use(middlewares.Logger)

	
	apiRouter := r.PathPrefix("/api").Subrouter()
	apiRouter.HandleFunc("/ping", ping).Methods("GET")
	
	RegisterAnalytics(apiRouter)
	
	handler := c.Handler(r)
	return handler
}

func ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"message": "pong"}`))
}
