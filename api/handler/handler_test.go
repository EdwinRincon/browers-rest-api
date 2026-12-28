package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	logger.Setup(logger.LogConfig{Output: io.Discard, Level: slog.LevelError})
	os.Exit(m.Run())
}

func serve(method, pattern, target, body string, h gin.HandlerFunc, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := gin.New()
	r.Handle(method, pattern, h)
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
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

func newTestUserHandler(users domain.UserRepository, auth domain.AuthenticationRepository) *UserHandler {
	return NewUserHandler(
		domainservice.NewAuthenticationDomainService(auth, users),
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
		{"name fails domain validation", `{"name":"An4","last_name":"Diaz","username":"ana@example.com"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestUserHandler(fakeUsers{}, nil)
			w := serve(http.MethodPost, "/users", "/users", tt.body, h.CreateUser)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d; body: %s", w.Code, tt.want, w.Body)
			}
		})
	}
}

func TestUpdateUserRejectsInvalidDataWithBadRequest(t *testing.T) {
	const id = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	h := newTestUserHandler(fakeUsers{existing: &domain.User{ID: id, Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1}}, nil)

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

func TestUpdateMatchAppliesExplicitZeroAndKeepsOmittedFields(t *testing.T) {
	repo := &fakeMatches{stored: domain.Match{ID: 7, Status: "completed", Location: "Home Ground", HomeGoals: 1, AwayGoals: 2}}
	h := NewMatchHandler(domainservice.NewMatchDomainService(repo))

	w := serve(http.MethodPut, "/matches/:id", "/matches/7", `{"home_goals":0}`, h.UpdateMatch)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	want := domain.Match{ID: 7, Status: "completed", Location: "Home Ground", HomeGoals: 0, AwayGoals: 2}
	if repo.stored != want {
		t.Errorf("stored = %+v, want %+v", repo.stored, want)
	}
}

type fakePlayerStats struct {
	domain.PlayerStatsRepository
	stored domain.PlayerStat
}

func (f *fakePlayerStats) GetPlayerStatByID(context.Context, uint64) (*domain.PlayerStat, error) {
	s := f.stored
	return &s, nil
}

func (f *fakePlayerStats) UpdatePlayerStat(_ context.Context, _ uint64, s *domain.PlayerStat) error {
	f.stored = *s
	return nil
}

type fakeTeams struct{ domain.TeamRepository }

func (fakeTeams) GetTeamByID(_ context.Context, id uint64) (*domain.Team, error) {
	if id == 404 {
		return nil, nil
	}
	return &domain.Team{ID: id}, nil
}

func newPlayerStatsFixture() (*fakePlayerStats, *PlayerStatsHandler) {
	repo := &fakePlayerStats{stored: domain.PlayerStat{
		ID: 7, PlayerID: 1, MatchID: 1, SeasonID: 1, Goals: 2, Assists: 1, IsStarting: true, IsMVP: true,
	}}
	return repo, NewPlayerStatsHandler(domainservice.NewPlayerStatsDomainService(repo, nil, nil, nil, fakeTeams{}))
}

func TestUpdatePlayerStatAppliesExplicitZeroAndKeepsOmittedFields(t *testing.T) {
	repo, h := newPlayerStatsFixture()

	w := serve(http.MethodPut, "/player-stats/:id", "/player-stats/7", `{"goals":0,"team_id":3}`, h.UpdatePlayerStat)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	got := repo.stored
	if got.Goals != 0 {
		t.Errorf("goals = %d, want 0", got.Goals)
	}
	if got.Assists != 1 || !got.IsStarting || !got.IsMVP {
		t.Errorf("omitted fields changed: %+v", got)
	}
	if got.TeamID == nil || *got.TeamID != 3 {
		t.Errorf("team ID = %v, want 3", got.TeamID)
	}
}

func TestUpdatePlayerStatRejectsMissingTeam(t *testing.T) {
	_, h := newPlayerStatsFixture()
	w := serve(http.MethodPut, "/player-stats/:id", "/player-stats/7", `{"team_id":404}`, h.UpdatePlayerStat)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404; body: %s", w.Code, w.Body)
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type failingAuth struct {
	domain.AuthenticationRepository
}

func (failingAuth) GenerateAccessToken(context.Context, *domain.User) (string, error) {
	return "", errors.New("signing failed")
}

// startOAuthLogin runs the login handler and returns its state and cookies.
// The token endpoint it configures accepts only the verifier matching the challenge.
func startOAuthLogin(t *testing.T, h *UserHandler) (string, []*http.Cookie) {
	t.Helper()
	var challenge string
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != challenge {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"token","token_type":"Bearer","expires_in":3600}`)
	}))
	t.Cleanup(tokens.Close)
	previous := config.OAuthConfig
	t.Cleanup(func() { config.OAuthConfig = previous })
	config.OAuthConfig = &oauth2.Config{ClientID: "id", Endpoint: oauth2.Endpoint{AuthURL: "https://idp.test/auth", TokenURL: tokens.URL}}

	w := serve(http.MethodGet, "/login", "/login", "", h.LoginWithGoogle)
	var body struct{ Data struct{ URL string } }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("login response: %v", err)
	}
	authURL, err := url.Parse(body.Data.URL)
	if err != nil {
		t.Fatalf("auth URL: %v", err)
	}
	challenge = authURL.Query().Get("code_challenge")
	return authURL.Query().Get("state"), w.Result().Cookies()
}

func TestLoginStoresPKCEVerifierInHTTPOnlyCookie(t *testing.T) {
	_, cookies := startOAuthLogin(t, newTestUserHandler(fakeUsers{}, nil))
	for _, c := range cookies {
		if c.Name == "oauth_verifier" {
			if !c.HttpOnly || c.MaxAge != 600 || c.Value == "" {
				t.Errorf("cookie = %+v, want a non-empty HttpOnly cookie lasting 600s", c)
			}
			return
		}
	}
	t.Error("oauth_verifier cookie not set")
}

func TestGoogleCallbackWritesOneErrorForInvalidState(t *testing.T) {
	h := newTestUserHandler(fakeUsers{}, nil)
	w := serve(http.MethodGet, "/cb", "/cb?state=forged&code=x", "", h.GoogleCallback)
	assertSingleJSONError(t, w, http.StatusUnauthorized)
}

func TestGoogleCallbackDoesNotRedirectWhenTokenGenerationFails(t *testing.T) {
	h := newTestUserHandler(fakeUsers{existing: &domain.User{ID: "ana-id", Username: "ana@gmail.com", RoleID: 1}}, failingAuth{})
	h.googleClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"email":"ana@gmail.com","email_verified":true}`))}, nil
	})
	state, cookies := startOAuthLogin(t, h)

	w := serve(http.MethodGet, "/cb", "/cb?code=x&state="+url.QueryEscape(state), "", h.GoogleCallback, cookies...)
	assertSingleJSONError(t, w, http.StatusInternalServerError)
}

func TestGoogleCallbackFinishesWithinServerWriteTimeout(t *testing.T) {
	h := newTestUserHandler(fakeUsers{}, nil)
	const serverWriteTimeout = 10 * time.Second
	start := time.Now()
	called := false
	h.googleClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		called = true
		deadline, ok := r.Context().Deadline()
		// http.Client.Timeout also sets a deadline, so require a margin below it.
		if !ok || deadline.Sub(start) > serverWriteTimeout-time.Second {
			t.Errorf("deadline is %v after the start, want under %v", deadline.Sub(start), serverWriteTimeout)
		}
		return nil, errors.New("stop here")
	})
	state, cookies := startOAuthLogin(t, h)

	w := serve(http.MethodGet, "/cb", "/cb?code=x&state="+url.QueryEscape(state), "", h.GoogleCallback, cookies...)
	if !called {
		t.Fatalf("user info was never requested; body: %s", w.Body)
	}
	assertSingleJSONError(t, w, http.StatusUnauthorized)
}

func TestGoogleCallbackRequiresVerifiedEmail(t *testing.T) {
	h := newTestUserHandler(fakeUsers{existing: &domain.User{ID: "ana-id", Username: "ana@gmail.com", RoleID: 1}}, failingAuth{})
	h.googleClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"email":"ana@gmail.com","email_verified":false}`))}, nil
	})
	state, cookies := startOAuthLogin(t, h)

	w := serve(http.MethodGet, "/cb", "/cb?code=x&state="+url.QueryEscape(state), "", h.GoogleCallback, cookies...)
	assertSingleJSONError(t, w, http.StatusUnauthorized)
}

func TestLoginCookiesAreSameSiteLax(t *testing.T) {
	_, cookies := startOAuthLogin(t, newTestUserHandler(fakeUsers{}, nil))
	for _, c := range cookies {
		if c.SameSite != http.SameSiteLaxMode {
			t.Errorf("cookie %s has SameSite %v, want Lax", c.Name, c.SameSite)
		}
	}
}

func TestUpdateUserRejectsUnsafeImageURL(t *testing.T) {
	h := newTestUserHandler(fakeUsers{}, nil)
	const id = "/users/7b3c1f0e-8a52-4c1e-9d55-0f3f3a0c9a11"
	w := serve(http.MethodPut, "/users/:id", id, `{"img_profile":"javascript:alert(1)"}`, h.UpdateUser)
	assertSingleJSONError(t, w, http.StatusBadRequest)
}

type pagedLineups struct {
	domain.LineupRepository
	pageSize int
}

func (p *pagedLineups) GetPaginatedLineups(_ context.Context, _, _ string, _, pageSize int) ([]domain.Lineup, int64, error) {
	p.pageSize = pageSize
	return nil, 0, nil
}

func TestLineupPageSizeIsCapped(t *testing.T) {
	repo := &pagedLineups{}
	h := NewLineupHandler(domainservice.NewLineupDomainService(repo, nil, nil))
	serve(http.MethodGet, "/lineups", "/lineups?pageSize=1000000", "", h.GetPaginatedLineups)
	if repo.pageSize != 10 {
		t.Errorf("page size = %d, want the default", repo.pageSize)
	}
}
