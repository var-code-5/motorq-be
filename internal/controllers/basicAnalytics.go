package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	// log "github.com/sirupsen/logrus"
	"github.com/var-code-5/motorq-be/internal/models"
)

func GetVeichleAnalytics(w http.ResponseWriter, r *http.Request) {

}

type FleetAnalyticsResp struct {
	Active        int `json:"active"`
	InActive      int `json:"inactive"`
	AvgFuelLevel  int `json:"avg_fuel_level"`
	TotalDistance int `json:"total_dist_travelled"`
	// AlertSummary string `json:"alert_summary"`
}

func GetFleetAnalytics(w http.ResponseWriter, r *http.Request) {
	fleet_id_param := r.URL.Query().Get("fleet_id")

	if fleet_id_param == ""{
		JsonErrorResponse(w,400,"please provide the fleet value")
		return
	}

	fleet_id, err := strconv.Atoi(fleet_id_param)

	var resp FleetAnalyticsResp

	if err != nil {
		JsonErrorResponse(w, 404, "invalid fleet_id")
		return
	}

	active, inactive, err := models.GetActiveVeichles(fleet_id)
	if err != nil {
		JsonErrorResponse(w, 500, "error fetching fleetAnalytics")
		return
	}

	resp.Active = active
	resp.InActive = inactive
	// resp.AvgFuelLevel = 1
	// resp.TotalDistance = 1

	avgfuel, err := models.GetFuelLevel(fleet_id)
	if err != nil {
		JsonErrorResponse(w, 500, "error fetching fleetAnalytics")
		return
	}

	resp.AvgFuelLevel = avgfuel

	totaldist, err := models.GetDistance(fleet_id)
	if err != nil {
		JsonErrorResponse(w, 500, "error fetching fleetAnalytics")
		return
	}

	resp.TotalDistance = totaldist
	resp.TotalDistance = 1

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
