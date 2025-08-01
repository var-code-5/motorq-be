package routes

import (
	"github.com/gorilla/mux"
	"github.com/var-code-5/motorq-be/internal/controllers"
)

func RegisterAnalytics(r *mux.Router) {
	s := r.PathPrefix("/analytics").Subrouter()
	// s.Use(middlewares.VerifyAccessToken)

	s.HandleFunc("/fleet", controllers.GetFleetAnalytics).Methods("GET") // make sure to add ?fleet_id
}
