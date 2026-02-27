package handler

import (
	"encoding/json"
	"net/http"
	"space-api/repository"
	"strings"
)

type SatelliteHandler struct {
	Repo repository.SatelliteRepository
}

func (h *SatelliteHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	satellites, err := h.Repo.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(satellites)
}

func (h *SatelliteHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/satellites/")

	satellite, err := h.Repo.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if satellite == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(satellite)
}
