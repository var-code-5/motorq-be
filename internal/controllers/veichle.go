package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/var-code-5/motorq-be/internal/models"
)

func AddVeichle(w http.ResponseWriter, r *http.Request) {
	var newVeichle models.Veichle
	if err := json.NewDecoder(r.Body).Decode(&newVeichle); err != nil {
		JsonErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

}
