package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	logger.Setup(logger.LogConfig{Output: io.Discard, Level: slog.LevelError})
	os.Exit(m.Run())
}

func serve(method, pattern, target, body string, h gin.HandlerFunc) *httptest.ResponseRecorder {
	r := gin.New()
	r.Handle(method, pattern, h)
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type fakeUsers struct {
	domain.UserRepository
	existing *domain.User
}

func (f fakeUsers) GetUserByUsername(context.Context, string) (*domain.User, error) {
	return f.existing, nil
}
func (f fakeUsers) GetUserByID(context.Context, string) (*domain.User, error) { return f.existing, nil }
func (fakeUsers) CreateUser(_ context.Context, u *domain.User) error {
	u.ID = "new-id"
	return nil
}

type fakeRoles struct{ domain.RoleRepository }

func (fakeRoles) GetRoleByName(_ context.Context, name string) (*domain.Role, error) {
	return &domain.Role{ID: 5, Name: name}, nil
}

func (fakeRoles) GetRoleByID(_ context.Context, id uint64) (*domain.Role, error) {
	if id == 9 {
		return nil, nil
	}
	return &domain.Role{ID: id, Name: domain.RoleTeam}, nil
}

func newTestUserHandler(users domain.UserRepository) *UserHandler {
	return NewUserHandler(
		domainservice.NewUserDomainService(users),
		domainservice.NewRoleDomainService(fakeRoles{}),
	)
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name, body string
		want       int
	}{
		{"valid email", `{"name":"Ana","last_name":"Diaz","username":"ana@example.com"}`, http.StatusCreated},
		{"username is not an email", `{"name":"Ana","last_name":"Diaz","username":"anadiaz"}`, http.StatusBadRequest},
		{"team role", `{"name":"Ana","last_name":"Diaz","username":"ana@example.com","role_id":5}`, http.StatusCreated},
		{"role without access", `{"name":"Ana","last_name":"Diaz","username":"ana@example.com","role_id":9}`, http.StatusBadRequest},
		{"name fails domain validation", `{"name":"An4","last_name":"Diaz","username":"ana@example.com"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestUserHandler(fakeUsers{})
			w := serve(http.MethodPost, "/users", "/users", tt.body, h.CreateUser)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d; body: %s", w.Code, tt.want, w.Body)
			}
		})
	}
}

func TestUpdateUserRejectsInvalidDataWithBadRequest(t *testing.T) {
	const id = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	h := newTestUserHandler(fakeUsers{existing: &domain.User{ID: id, Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1}})

	w := serve(http.MethodPut, "/users/:id", "/users/"+id, `{"name":"An4"}`, h.UpdateUser)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400; body: %s", w.Code, w.Body)
	}
}

type fakeMatches struct {
	domain.MatchRepository
	stored domain.Match
}

func (f *fakeMatches) GetMatchByID(context.Context, uint64) (*domain.Match, error) {
	m := f.stored
	return &m, nil
}

func (f *fakeMatches) UpdateMatch(_ context.Context, _ uint64, m *domain.Match) error {
	f.stored = *m
	return nil
}

// noFollowers is for the tests where nobody follows the matches.
type noFollowers struct{}

func (noFollowers) Publish(context.Context, uint64) *domain.LiveMatch { return nil }

func TestUpdateMatchAppliesExplicitZeroAndKeepsOmittedFields(t *testing.T) {
	repo := &fakeMatches{stored: domain.Match{ID: 7, Status: "completed", Location: "Home Ground", HomeTeamID: 1, AwayTeamID: 2, SeasonID: 1, HomeGoals: 1, AwayGoals: 2}}
	h := NewMatchHandler(domainservice.NewMatchDomainService(repo, nil, noFollowers{}))

	w := serve(http.MethodPut, "/matches/:id", "/matches/7", `{"home_goals":0,"updated_at":"2026-05-10T12:00:00Z"}`, h.UpdateMatch)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	want := domain.Match{ID: 7, Status: "completed", Location: "Home Ground", HomeTeamID: 1, AwayTeamID: 2, SeasonID: 1, HomeGoals: 0, AwayGoals: 2,
		UpdatedAt: time.Date(2026, time.May, 10, 12, 0, 0, 0, time.UTC)}
	if repo.stored != want {
		t.Errorf("stored = %+v, want %+v", repo.stored, want)
	}
}

func assertSingleJSONError(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Errorf("status = %d, want %d", w.Code, status)
	}
	if !json.Valid(w.Body.Bytes()) {
		t.Errorf("body is not a single JSON document: %s", w.Body)
	}
	if loc := w.Header().Get("Location"); loc != "" {
		t.Errorf("error response redirects to %q", loc)
	}
}

func TestUpdateUserRejectsUnsafeImageURL(t *testing.T) {
	h := newTestUserHandler(fakeUsers{})
	const id = "/users/7b3c1f0e-8a52-4c1e-9d55-0f3f3a0c9a11"
	w := serve(http.MethodPut, "/users/:id", id, `{"img_profile":"javascript:alert(1)"}`, h.UpdateUser)
	assertSingleJSONError(t, w, http.StatusBadRequest)
}

// listedMatches records what the handler asks for.
type listedMatches struct {
	domain.MatchRepository
	calls    int
	pageSize int
	filter   domain.MatchFilter
}

func (l *listedMatches) GetPaginatedMatches(_ context.Context, filter domain.MatchFilter, _, _ string, _, pageSize int) ([]domain.Match, int64, error) {
	l.calls++
	l.pageSize, l.filter = pageSize, filter
	return nil, 0, nil
}

func TestMatchListParameters(t *testing.T) {
	repo := &listedMatches{}
	h := NewMatchHandler(domainservice.NewMatchDomainService(repo, nil, noFollowers{}))
	serve(http.MethodGet, "/matches", "/matches?pageSize=1000000&season_id=3&team_id=4&status=completed", "", h.GetPaginatedMatches)
	if repo.pageSize != 10 {
		t.Errorf("page size = %d, want the default", repo.pageSize)
	}
	if f := repo.filter; f.SeasonID == nil || *f.SeasonID != 3 || f.TeamID == nil || *f.TeamID != 4 || f.Status != "completed" {
		t.Errorf("filter = %+v", f)
	}

	// Ignoring an invalid filter would show the matches of every season
	w := serve(http.MethodGet, "/matches", "/matches?season_id=x", "", h.GetPaginatedMatches)
	assertSingleJSONError(t, w, http.StatusBadRequest)
	if repo.calls != 1 {
		t.Error("the list was read with an invalid filter")
	}
}
