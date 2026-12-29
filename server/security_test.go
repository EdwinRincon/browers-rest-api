package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt/v5"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
)

const (
	testSecret = "test-secret-with-at-least-32-bytes!!"
	testOrigin = "https://club.example.com"
)

var (
	adminRole = &domain.Role{ID: 1, Name: "admin"}
	teamRole  = &domain.Role{ID: 2, Name: "team"}
)

const (
	adminID = "0b7e0f6e-3c1d-4f0e-9a51-2f3f4d0c1a01"
	teamID  = "0b7e0f6e-3c1d-4f0e-9a51-2f3f4d0c1a02"
)

// userStore is an in-memory user repository.
type userStore struct {
	domain.UserRepository
	users map[string]domain.User
	err   error
}

func (s *userStore) GetUserByID(_ context.Context, id string) (*domain.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	u, ok := s.users[id]
	if !ok {
		return nil, nil
	}
	return &u, nil
}

func (s *userStore) GetPaginatedUsers(context.Context, string, string, int, int) ([]domain.User, int64, error) {
	return []domain.User{{Username: "private@example.com"}}, 1, nil
}

func (s *userStore) RevokeSessions(_ context.Context, id string) error {
	u := s.users[id]
	u.SessionVersion++
	s.users[id] = u
	return nil
}

type roleStore struct{ domain.RoleRepository }

func (roleStore) GetRoleByID(_ context.Context, id uint64) (*domain.Role, error) {
	if id == adminRole.ID {
		return adminRole, nil
	}
	return teamRole, nil
}

func (roleStore) GetPaginatedRoles(context.Context, string, string, int, int) ([]domain.Role, int64, error) {
	return nil, 0, nil
}

// app is the real router and middleware chain on top of in-memory repositories.
type app struct {
	*testing.T
	router   *gin.Engine
	services *Services
	store    *userStore
	logs     *bytes.Buffer
}

func newApp(t *testing.T) *app {
	t.Helper()
	gin.SetMode(gin.TestMode)
	t.Setenv("GIN_MODE", "release")
	secretFile := filepath.Join(t.TempDir(), "jwt")
	if err := os.WriteFile(secretFile, []byte(testSecret), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET_FILE", secretFile)
	t.Setenv("WEB_ORIGIN", testOrigin)
	logs := &bytes.Buffer{}
	logger.Setup(logger.LogConfig{Output: logs, Format: logger.JSONFormat})

	store := &userStore{users: map[string]domain.User{
		adminID: {ID: adminID, Username: "admin@example.com", RoleID: 1, Role: adminRole},
		teamID:  {ID: teamID, Username: "team@example.com", RoleID: 2, Role: teamRole},
	}}
	s := NewServer()
	services := initializeServices(&Repositories{
		User: store, Role: roleStore{}, Authentication: persistence.NewAuthenticationRepository(s.JWTSecret),
	})
	initializeRoutes(s.Router, initializeHandlers(services, s.Web), services)
	return &app{T: t, router: s.Router, services: services, store: store, logs: logs}
}

func (a *app) token(id string) string {
	a.Helper()
	u := a.store.users[id]
	token, err := a.services.AuthenticationDomain.GenerateToken(context.Background(), &u)
	if err != nil {
		a.Fatal(err)
	}
	return token
}

func (a *app) do(method, path, token string, body io.Reader, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	return w
}

func (a *app) wantStatus(w *httptest.ResponseRecorder, want int) {
	a.Helper()
	if w.Code != want {
		a.Errorf("status = %d, want %d; body: %s", w.Code, want, w.Body)
	}
}

func TestUserDataIsAdminOnly(t *testing.T) {
	a := newApp(t)
	a.wantStatus(a.do(http.MethodGet, "/api/users", "", nil), http.StatusUnauthorized)
	a.wantStatus(a.do(http.MethodGet, "/api/users", a.token(teamID), nil), http.StatusForbidden)
	a.wantStatus(a.do(http.MethodGet, "/api/users", a.token(adminID), nil), http.StatusOK)
}

func TestSessionsLastTwoHours(t *testing.T) {
	a := newApp(t)
	payload, err := base64.RawURLEncoding.DecodeString(strings.Split(a.token(adminID), ".")[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims struct{ Iat, Exp int64 }
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatal(err)
	}
	if got := time.Duration(claims.Exp-claims.Iat) * time.Second; got != 2*time.Hour {
		t.Errorf("a session lasts %s", got)
	}
}

func TestOnlyAdministratorsRunTheMatches(t *testing.T) {
	a := newApp(t)
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/admin/matches/1/start"},
		{http.MethodPost, "/api/admin/matches/1/finish"},
		{http.MethodPost, "/api/admin/matches/1/goals"},
		{http.MethodDelete, "/api/admin/matches/1/goals/1"},
	} {
		a.wantStatus(a.do(route.method, route.path, "", nil), http.StatusUnauthorized)
		a.wantStatus(a.do(route.method, route.path, a.token(teamID), nil), http.StatusForbidden)
	}
}

func TestOnlyAdministratorsModerateTheChat(t *testing.T) {
	a := newApp(t)
	for _, route := range []struct{ method, path string }{
		{http.MethodDelete, "/api/admin/matches/1/chat/messages/1"},
		{http.MethodPost, "/api/admin/matches/1/chat/messages/1/mute"},
		{http.MethodDelete, "/api/admin/matches/1/chat/mutes"},
		{http.MethodPut, "/api/admin/matches/1/chat/mode"},
	} {
		a.wantStatus(a.do(route.method, route.path, "", nil), http.StatusUnauthorized)
		a.wantStatus(a.do(route.method, route.path, a.token(teamID), nil), http.StatusForbidden)
	}
}

func TestOnlyTheTeamUsesTheCameras(t *testing.T) {
	a := newApp(t)
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/matches/1/cameras"},
		{http.MethodDelete, "/api/cameras/1"},
	} {
		a.wantStatus(a.do(route.method, route.path, "", nil), http.StatusUnauthorized)
	}
	// The team can use them, but this server has none
	a.wantStatus(a.do(http.MethodDelete, "/api/cameras/1", a.token(teamID), nil), http.StatusServiceUnavailable)
}

func TestRoleChangeAppliesToExistingTokens(t *testing.T) {
	a := newApp(t)
	token := a.token(adminID)
	a.wantStatus(a.do(http.MethodGet, "/api/admin/roles", token, nil), http.StatusOK)

	demoted := a.store.users[adminID]
	demoted.RoleID, demoted.Role = teamRole.ID, teamRole
	a.store.users[adminID] = demoted
	a.wantStatus(a.do(http.MethodGet, "/api/admin/roles", token, nil), http.StatusForbidden)
}

func TestDeletedUserTokenIsRejected(t *testing.T) {
	a := newApp(t)
	token := a.token(adminID)
	delete(a.store.users, adminID)
	a.wantStatus(a.do(http.MethodGet, "/api/admin/roles", token, nil), http.StatusUnauthorized)
}

func TestLogoutRevokesTokenAndClearsCookie(t *testing.T) {
	a := newApp(t)
	token := a.token(adminID)

	w := a.do(http.MethodPost, "/api/auth/logout", token, nil)
	a.wantStatus(w, http.StatusNoContent)
	if c := w.Header().Get("Set-Cookie"); !strings.HasPrefix(c, "token=;") || !strings.Contains(c, "Max-Age=0") {
		t.Errorf("Set-Cookie = %q, want the token cookie cleared", c)
	}
	a.wantStatus(a.do(http.MethodGet, "/api/admin/roles", token, nil), http.StatusUnauthorized)
	a.wantStatus(a.do(http.MethodGet, "/api/admin/roles", a.token(adminID), nil), http.StatusOK)
}

func TestForgedOrIncompleteTokensAreRejected(t *testing.T) {
	a := newApp(t)
	exp := time.Now().Add(time.Hour).Unix()
	sign := func(m jwtlib.SigningMethod, key any, claims jwtlib.MapClaims) string {
		token, err := jwtlib.NewWithClaims(m, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	tests := map[string]string{
		"no expiry":           sign(jwtlib.SigningMethodHS256, []byte(testSecret), jwtlib.MapClaims{"iss": "browersfc-api", "sub": adminID, "username": "x", "role": "admin"}),
		"expired":             sign(jwtlib.SigningMethodHS256, []byte(testSecret), jwtlib.MapClaims{"iss": "browersfc-api", "sub": adminID, "exp": 1}),
		"wrong issuer":        sign(jwtlib.SigningMethodHS256, []byte(testSecret), jwtlib.MapClaims{"iss": "other", "sub": adminID, "exp": exp, "role": "admin"}),
		"other algorithm":     sign(jwtlib.SigningMethodHS512, []byte(testSecret), jwtlib.MapClaims{"iss": "browersfc-api", "sub": adminID, "exp": exp, "role": "admin"}),
		"alg none":            sign(jwtlib.SigningMethodNone, jwtlib.UnsafeAllowNoneSignatureType, jwtlib.MapClaims{"iss": "browersfc-api", "sub": adminID, "exp": exp, "role": "admin"}),
		"wrong key":           sign(jwtlib.SigningMethodHS256, []byte("another-secret-with-32-bytes-or-more"), jwtlib.MapClaims{"iss": "browersfc-api", "sub": adminID, "exp": exp}),
		"role claim, no user": sign(jwtlib.SigningMethodHS256, []byte(testSecret), jwtlib.MapClaims{"iss": "browersfc-api", "exp": exp, "username": "x", "role": "admin"}),
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if w := a.do(http.MethodGet, "/api/admin/roles", token, nil); w.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", w.Code)
			}
		})
	}
	if !strings.Contains(a.logs.String(), `"event":"authentication_failed"`) {
		t.Error("rejected tokens are not logged as security events")
	}
}

func TestDatabaseFailureDuringAuthenticationIsNotReportedAsUnauthorized(t *testing.T) {
	a := newApp(t)
	token := a.token(adminID)
	a.store.err = errors.New("database is down")
	w := a.do(http.MethodGet, "/api/admin/roles", token, nil)
	a.wantStatus(w, http.StatusInternalServerError)
	if strings.Contains(w.Body.String(), "database is down") {
		t.Errorf("internal error leaked: %s", w.Body)
	}
}

func TestPanicReturnsGenericJSONAndIsLogged(t *testing.T) {
	a := newApp(t)
	a.router.GET("/panic", func(*gin.Context) { panic("secret detail") })
	w := a.do(http.MethodGet, "/panic", "", nil)
	a.wantStatus(w, http.StatusInternalServerError)
	if !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), "secret detail") {
		t.Errorf("body = %q, want generic JSON", w.Body)
	}
	if !strings.Contains(a.logs.String(), `"status":500`) || !strings.Contains(a.logs.String(), `"msg":"panic recovered"`) {
		t.Errorf("panic was not logged: %s", a.logs)
	}
}

func TestClientIPIgnoresSpoofedForwardedFor(t *testing.T) {
	a := newApp(t)
	var ip string
	a.router.GET("/ip", func(c *gin.Context) { ip = c.ClientIP() })
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "172.18.0.3:1234" // nginx
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.9")
	a.router.ServeHTTP(httptest.NewRecorder(), req)
	if ip != "203.0.113.9" {
		t.Errorf("client IP = %q, want the address seen by nginx", ip)
	}
}

type countingReader struct{ n int }

func (r *countingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	r.n += len(p)
	if r.n > 8<<20 {
		return 0, io.EOF
	}
	return len(p), nil
}

func TestRequestBodySizeIsLimited(t *testing.T) {
	a := newApp(t)
	body := &countingReader{}
	a.wantStatus(a.do(http.MethodPost, "/api/admin/teams", a.token(adminID), body), http.StatusBadRequest)
	if body.n > 2<<20 {
		t.Errorf("server read %d bytes of the body, want about 1 MiB at most", body.n)
	}
}

func TestInvalidRequestIDIsReplaced(t *testing.T) {
	a := newApp(t)
	for id, keep := range map[string]bool{"0.1-10.0.0.1-5-1-1.5": true, "a b\tforged": false, strings.Repeat("x", 500): false} {
		got := a.do(http.MethodGet, "/none", "", nil, "X-Request-ID", id).Header().Get("X-Request-ID")
		if (got == id) != keep || got == "" {
			t.Errorf("X-Request-ID %.20q became %.40q, keep = %v", id, got, keep)
		}
	}
}

func TestLogsContainNoEmailAddresses(t *testing.T) {
	a := newApp(t)
	a.do(http.MethodGet, "/api/users", a.token(adminID), nil)
	a.do(http.MethodGet, "/api/users", a.token(teamID), nil)
	if strings.Contains(a.logs.String(), "@example.com") {
		t.Errorf("logs contain an email address: %s", a.logs)
	}
	if !strings.Contains(a.logs.String(), `"user_id":"`+teamID+`"`) {
		t.Error("logs do not identify the user by ID")
	}
}

func TestSwaggerIsServedOnlyInDevelopment(t *testing.T) {
	for mode, want := range map[string]int{"release": http.StatusNotFound, "debug": http.StatusOK} {
		t.Setenv("GIN_MODE", mode)
		r := gin.New()
		registerSwagger(r)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
		if w.Code != want {
			t.Errorf("GIN_MODE=%s: status = %d, want %d", mode, w.Code, want)
		}
	}
}

func TestDevelopmentAcceptsOnlyLocalhost(t *testing.T) {
	a := newApp(t)
	previous := config.Config.IsDevelopment
	t.Cleanup(func() { config.Config.IsDevelopment = previous })
	config.Config.IsDevelopment = true
	for host, want := range map[string]int{
		"localhost:5050":     http.StatusUnauthorized,
		"localhost.evil.com": http.StatusBadRequest,
		"evil.com":           http.StatusBadRequest,
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/users/me", nil)
		req.Host = host
		w := httptest.NewRecorder()
		a.router.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("host %s: status = %d, want %d", host, w.Code, want)
		}
	}
}
