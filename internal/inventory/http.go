package inventory

import (
	"encoding/json"
	"net/http"
)

type submitRequest struct {
	BatchID string        `json:"batch_id"`
	Items   []Reservation `json:"items"`
}

func NewHandler(service *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/reservations/batches", func(w http.ResponseWriter, r *http.Request) {
		var request submitRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := service.Submit(request.BatchID, request.Items); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	return mux
}
