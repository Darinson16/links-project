package customjson

import (
	"encoding/json"
	"net/http"

	"github.com/Darinson16/links_project/apps/api/models"
)

func WriteSuccessResponse(w http.ResponseWriter, r *http.Request, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.SendSuccessResponse(r.Context(), message, data))

}

func WriteErrorResponse(w http.ResponseWriter, r *http.Request, status int, message string, err string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.SendErrorResponse(r.Context(), status, message, err))
}

func ReadBodyRequest(r *http.Request, data any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}
