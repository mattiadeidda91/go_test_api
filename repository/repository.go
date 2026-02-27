package repository

import (
	"encoding/json"
	"os"
	"space-api/models"
)

type SatelliteRepository interface {
	GetAll() ([]models.Satellite, error)
	GetByID(id string) (*models.Satellite, error)
}

type JSONSatelliteRepository struct {
	FilePath string
}

func (r *JSONSatelliteRepository) loadData() ([]models.Satellite, error) {
	file, err := os.ReadFile(r.FilePath)
	if err != nil {
		return nil, err
	}

	var satellites []models.Satellite
	err = json.Unmarshal(file, &satellites)
	if err != nil {
		return nil, err
	}

	return satellites, nil
}

func (r *JSONSatelliteRepository) GetAll() ([]models.Satellite, error) {
	return r.loadData()
}

func (r *JSONSatelliteRepository) GetByID(id string) (*models.Satellite, error) {
	satellites, err := r.loadData()
	if err != nil {
		return nil, err
	}

	for _, s := range satellites {
		if s.ID == id {
			return &s, nil
		}
	}

	return nil, nil
}
