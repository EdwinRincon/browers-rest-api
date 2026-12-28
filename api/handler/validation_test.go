package handler

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/gin-gonic/gin"
)

type storedTeam struct{ domain.TeamRepository }

func (storedTeam) GetTeamByID(context.Context, uint64) (*domain.Team, error) {
	return &domain.Team{ID: 1, FullName: "Browers", ShortName: "BFC", PrimaryColor: "red", SecondaryColor: "white", Shield: "https://example.com/s.png"}, nil
}

type storedSeason struct{ domain.SeasonRepository }

func (storedSeason) GetSeasonByID(context.Context, uint64) (*domain.Season, error) {
	return &domain.Season{
		ID:        1,
		Year:      2025,
		StartDate: time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC),
	}, nil
}

// Each body passes request binding but breaks a domain rule.
func TestDomainValidationFailureIsBadRequest(t *testing.T) {
	team := NewTeamHandler(domainservice.NewTeamDomainService(storedTeam{}))
	season := NewSeasonHandler(domainservice.NewSeasonDomainService(storedSeason{}))
	role := NewRoleHandler(domainservice.NewRoleDomainService(fakeRoles{}))

	tests := []struct {
		name, method, pattern, target, body string
		handler                             gin.HandlerFunc
	}{
		{"create team with equal colors", http.MethodPost, "/teams", "/teams",
			`{"full_name":"Browers","short_name":"BFC","primary_color":"red","secondary_color":"red","shield":"https://example.com/s.png"}`, team.CreateTeam},
		{"update team to equal colors", http.MethodPut, "/teams/:id", "/teams/1",
			`{"secondary_color":"red"}`, team.UpdateTeam},
		{"create season shorter than a day", http.MethodPost, "/seasons", "/seasons",
			`{"year":2025,"start_date":"2025-08-01T00:00:00Z","end_date":"2025-08-01T01:00:00Z"}`, season.CreateSeason},
		{"update season to end before it starts", http.MethodPut, "/seasons/:id", "/seasons/1",
			`{"end_date":"2025-01-01T00:00:00Z"}`, season.UpdateSeason},
		{"create role with invalid name", http.MethodPost, "/roles", "/roles",
			`{"name":"bad name","description":"x"}`, role.CreateRole},
		{"update role to invalid name", http.MethodPut, "/roles/:id", "/roles/1",
			`{"name":"bad name"}`, role.UpdateRole},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serve(tt.method, tt.pattern, tt.target, tt.body, tt.handler)
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400; body: %s", w.Code, w.Body)
			}
		})
	}
}
