package tests

import (
	"net/http"
	"net/http/httptest"
	"space-api/handler"
	"space-api/models"
	"testing"
)

type MockRepo struct{}

func (m *MockRepo) GetAll() ([]models.Satellite, error) {
	return []models.Satellite{
		{ID: "TEST-1", Name: "TestSat", Agency: "ESA", LaunchYear: 2020, Active: true},
	}, nil
}

func (m *MockRepo) GetByID(id string) (*models.Satellite, error) {
	return &models.Satellite{ID: id, Name: "MockSat", Agency: "ESA", LaunchYear: 2020, Active: true}, nil
}

func TestGetAll(t *testing.T) {
	repo := &MockRepo{}
	h := &handler.SatelliteHandler{Repo: repo}

	req := httptest.NewRequest("GET", "/satellites", nil)
	w := httptest.NewRecorder()

	h.GetAll(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 but got %d", w.Code)
	}
}
