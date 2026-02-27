package main

import (
	"log"
	"net/http"
	"space-api/handler"
	"space-api/repository"
)

func main() {
	repo := &repository.JSONSatelliteRepository{FilePath: "data/data.json"}
	h := &handler.SatelliteHandler{Repo: repo}

	http.HandleFunc("/satellites", h.GetAll)
	http.HandleFunc("/satellites/", h.GetByID)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
