package models

type Satellite struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Agency     string `json:"agency"`
	LaunchYear int    `json:"launch_year"`
	Active     bool   `json:"active"`
}
