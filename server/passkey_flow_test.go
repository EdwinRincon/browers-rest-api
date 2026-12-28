package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/passkey"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"github.com/descope/virtualwebauthn"
	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const firstAdmin = "admin@example.com"

// club is the whole API on top of a real database.
type club struct {
	*app
	db  *gorm.DB
	web config.Web
}

func newClub(t *testing.T) *club {
	t.Helper()
	db := newTestDB(t)
	gin.SetMode(gin.TestMode)
	t.Setenv("GIN_MODE", "release")
	t.Setenv("WEB_ORIGIN", testOrigin)
	secretFile := filepath.Join(t.TempDir(), "jwt")
	if err := os.WriteFile(secretFile, []byte(testSecret), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET_FILE", secretFile)
	logs := &bytes.Buffer{}
	logger.Setup(logger.LogConfig{Output: logs, Format: logger.JSONFormat})

	s := NewServer()
	verifier, err := passkey.NewVerifier(s.Web.Origin, s.Web.Domain, clubName)
	if err != nil {
		t.Fatal(err)
	}
	services := initializeServices(initializeRepositories(db, s.JWTSecret, verifier))
	initializeRoutes(s.Router, initializeHandlers(services, s.Web), services)
	return &club{app: &app{T: t, router: s.Router, services: services, logs: logs}, db: db, web: s.Web}
}

var createSchema sync.Once

// newTestDB returns an empty, migrated database in a schema of its own, because the tests
// of other packages use the same database in parallel.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	const schema = "server_test"
	open := func(dsn string) *gorm.DB {
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:                                   gormlogger.Default.LogMode(gormlogger.Silent),
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if err != nil {
			t.Fatalf("open database: %v", err)
		}
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = sqlDB.Close() })
		return db
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a URL")
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	createSchema.Do(func() {
		if err := open(dsn).Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE; CREATE SCHEMA " + schema).Error; err != nil {
			t.Fatalf("create schema: %v", err)
		}
		if err := orm.Migrate(open(u.String())); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	})
	db := open(u.String())
	if err := db.Exec("TRUNCATE roles, users, players, passkeys, invitations, auth_challenges RESTART IDENTITY").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if err := orm.EnsureRoles(db); err != nil {
		t.Fatalf("create roles: %v", err)
	}
	return db
}

// device holds one passkey, like a phone.
type device struct {
	origin           string
	domain           string
	authenticator    virtualwebauthn.Authenticator
	credential       virtualwebauthn.Credential
	extensionOutputs map[string]any
}

func newDevice() *device {
	return &device{
		origin: testOrigin, domain: "club.example.com",
		authenticator: virtualwebauthn.NewAuthenticator(),
		credential:    virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2),
	}
}

func (d *device) party() virtualwebauthn.RelyingParty {
	return virtualwebauthn.RelyingParty{ID: d.domain, Origin: d.origin}
}

func (c *club) post(path, token string, body any) *httptest.ResponseRecorder {
	c.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		c.Fatal(err)
	}
	return c.do(http.MethodPost, path, token, bytes.NewReader(encoded))
}

func decode[T any](c *club, w *httptest.ResponseRecorder, status int) T {
	c.Helper()
	var response struct {
		Data T `json:"data"`
	}
	if w.Code != status {
		c.Fatalf("status = %d, want %d; body: %s", w.Code, status, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		c.Fatal(err)
	}
	return response.Data
}

// answer adds the extension outputs of the device to its response.
func (d *device) answer(c *club, response string) json.RawMessage {
	c.Helper()
	if d.extensionOutputs == nil {
		return json.RawMessage(response)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(response), &fields); err != nil {
		c.Fatal(err)
	}
	fields["clientExtensionResults"] = d.extensionOutputs
	changed, err := json.Marshal(fields)
	if err != nil {
		c.Fatal(err)
	}
	return changed
}

// create makes the device answer a registration.
func (d *device) create(c *club, ceremony dto.CeremonyResponse) dto.RegisterPasskeyRequest {
	c.Helper()
	options, err := virtualwebauthn.ParseAttestationOptions(string(ceremony.Options))
	if err != nil {
		c.Fatal(err)
	}
	d.authenticator.Options.UserHandle = []byte(options.UserID)
	response := virtualwebauthn.CreateAttestationResponse(d.party(), d.authenticator, d.credential, *options)
	return dto.RegisterPasskeyRequest{ChallengeID: ceremony.ChallengeID, Credential: d.answer(c, response), Name: "Phone"}
}

// sign makes the device answer a login.
func (d *device) sign(c *club, ceremony dto.CeremonyResponse) dto.FinishLoginRequest {
	c.Helper()
	options, err := virtualwebauthn.ParseAssertionOptions(string(ceremony.Options))
	if err != nil {
		c.Fatal(err)
	}
	response := virtualwebauthn.CreateAssertionResponse(d.party(), d.authenticator, d.credential, *options)
	return dto.FinishLoginRequest{ChallengeID: ceremony.ChallengeID, Credential: d.answer(c, response)}
}

func (c *club) inviteAdmin(email string) string {
	c.Helper()
	link, err := InviteAdmin(context.Background(), c.db, c.web, email)
	if err != nil {
		c.Fatalf("invite admin: %v", err)
	}
	return c.invitationToken(link)
}

func (c *club) invitationToken(link string) string {
	c.Helper()
	token, found := strings.CutPrefix(link, testOrigin+"/invitation#")
	if !found {
		c.Fatalf("invitation link = %q", link)
	}
	return token
}

func (c *club) redeem(invitation string, d *device) *httptest.ResponseRecorder {
	c.Helper()
	opened := decode[dto.CeremonyResponse](c, c.post("/api/auth/invitations/begin", "", dto.BeginInvitationRequest{Token: invitation}), http.StatusOK)
	return c.post("/api/auth/invitations/finish", "", dto.FinishInvitationRequest{
		BeginInvitationRequest: dto.BeginInvitationRequest{Token: invitation},
		RegisterPasskeyRequest: d.create(c, opened),
	})
}

func (c *club) logIn(d *device) *httptest.ResponseRecorder {
	c.Helper()
	ceremony := decode[dto.CeremonyResponse](c, c.post("/api/auth/login/begin", "", nil), http.StatusOK)
	return c.post("/api/auth/login/finish", "", d.sign(c, ceremony))
}

// session returns the token of a successful login, after checking its cookie.
func (c *club) session(w *httptest.ResponseRecorder) string {
	c.Helper()
	c.wantStatus(w, http.StatusNoContent)
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "token" && cookie.Value != "" {
			if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode && cookie.SameSite != http.SameSiteStrictMode {
				c.Errorf("the session cookie is not protected: %+v", cookie)
			}
			return cookie.Value
		}
	}
	c.Fatal("no session cookie")
	return ""
}

// newAdmin returns the device and the session of a new administrator.
func (c *club) newAdmin(email string) (*device, string) {
	c.Helper()
	d := newDevice()
	return d, c.session(c.redeem(c.inviteAdmin(email), d))
}

// newMember creates a user of the team through the API and returns their ID and invitation.
func (c *club) newMember(admin, email string) (id, invitation string) {
	c.Helper()
	user := decode[dto.UserShort](c, c.post("/api/admin/users", admin, map[string]string{
		"name": "Ana", "last_name": "Diaz", "username": email,
	}), http.StatusCreated)
	created := decode[dto.InvitationResponse](c, c.post("/api/admin/users/"+user.ID+"/invitation", admin, nil), http.StatusCreated)
	if left := time.Until(created.ExpiresAt); left < 23*time.Hour || left > 24*time.Hour {
		c.Errorf("the invitation lasts %v, want 24 hours", left)
	}
	return user.ID, c.invitationToken(created.URL)
}

// age returns the same session as if the login had happened earlier.
func (c *club) age(token string, by time.Duration) string {
	c.Helper()
	claims := jwtlib.MapClaims{}
	if _, _, err := jwtlib.NewParser().ParseUnverified(token, claims); err != nil {
		c.Fatal(err)
	}
	claims["iat"] = time.Now().Add(-by).Unix()
	aged, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		c.Fatal(err)
	}
	return aged
}

func TestInvitedMemberLogsInWithAPasskeyAndHasNoAdminAccess(t *testing.T) {
	c := newClub(t)
	_, admin := c.newAdmin(firstAdmin)
	_, invitation := c.newMember(admin, "ana@example.com")
	phone := newDevice()
	c.session(c.redeem(invitation, phone))

	member := c.session(c.logIn(phone))
	c.wantStatus(c.do(http.MethodGet, "/api/users/me", member, nil), http.StatusOK)
	for _, path := range []string{"/api/users", "/api/admin/players", "/api/admin/roles"} {
		c.wantStatus(c.do(http.MethodGet, path, member, nil), http.StatusForbidden)
	}
	c.wantStatus(c.post("/api/admin/users", member, nil), http.StatusForbidden)

	if logs := c.logs.String(); strings.Contains(logs, invitation) || strings.Contains(logs, member) || strings.Contains(logs, "ana@example.com") {
		t.Error("the logs contain a secret or an email address")
	}
}

func TestUnrequestedExtensionOutputsAreIgnored(t *testing.T) {
	c := newClub(t)
	d := newDevice()
	// Windows adds this one on its own
	d.extensionOutputs = map[string]any{"credProps": map[string]any{"rk": true}}

	c.session(c.redeem(c.inviteAdmin("admin@example.com"), d))
	c.session(c.logIn(d))
}

func TestInvitationWorksOnce(t *testing.T) {
	c := newClub(t)
	invitation := c.inviteAdmin(firstAdmin)
	opened := decode[dto.CeremonyResponse](c, c.post("/api/auth/invitations/begin", "", dto.BeginInvitationRequest{Token: invitation}), http.StatusOK)
	c.session(c.redeem(invitation, newDevice()))

	begin := dto.BeginInvitationRequest{Token: invitation}
	c.wantStatus(c.post("/api/auth/invitations/begin", "", begin), http.StatusNotFound)
	c.wantStatus(c.post("/api/auth/invitations/finish", "", dto.FinishInvitationRequest{
		BeginInvitationRequest: begin, RegisterPasskeyRequest: newDevice().create(c, opened),
	}), http.StatusNotFound)
}

func TestConcurrentUsesOfAnInvitationCreateOnePasskey(t *testing.T) {
	c := newClub(t)
	invitation := c.inviteAdmin(firstAdmin)
	const attempts = 5
	requests := make([]dto.FinishInvitationRequest, attempts)
	for i := range requests {
		begin := dto.BeginInvitationRequest{Token: invitation}
		opened := decode[dto.CeremonyResponse](c, c.post("/api/auth/invitations/begin", "", begin), http.StatusOK)
		requests[i] = dto.FinishInvitationRequest{BeginInvitationRequest: begin, RegisterPasskeyRequest: newDevice().create(c, opened)}
	}

	codes := make([]int, attempts)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() { codes[i] = c.post("/api/auth/invitations/finish", "", requests[i]).Code })
	}
	wg.Wait()

	accepted := 0
	for _, code := range codes {
		if code == http.StatusNoContent {
			accepted++
		} else if code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", code)
		}
	}
	var stored int64
	c.db.Model(&model.Passkey{}).Count(&stored)
	if accepted != 1 || stored != 1 {
		t.Errorf("%d requests were accepted and %d passkeys stored, want 1 and 1", accepted, stored)
	}
}

func TestExpiredAndReplacedInvitationsAreRejected(t *testing.T) {
	c := newClub(t)
	replaced := c.inviteAdmin(firstAdmin)
	current := c.inviteAdmin(firstAdmin)
	begin := func(token string) *httptest.ResponseRecorder {
		return c.post("/api/auth/invitations/begin", "", dto.BeginInvitationRequest{Token: token})
	}
	c.wantStatus(begin(replaced), http.StatusNotFound)
	c.wantStatus(begin(current), http.StatusOK)

	c.db.Exec("UPDATE invitations SET expires_at = ?", time.Now().Add(-time.Second))
	c.wantStatus(begin(current), http.StatusNotFound)
	c.wantStatus(begin("made-up"), http.StatusNotFound)
}

func TestInvitationSecretIsNotStored(t *testing.T) {
	c := newClub(t)
	invitation := c.inviteAdmin(firstAdmin)
	var stored string
	c.db.Raw("SELECT token_hash FROM invitations").Scan(&stored)
	if stored == "" || stored == invitation {
		t.Errorf("stored token = %q, want only its hash", stored)
	}
}

func TestNewInvitationReplacesALostDevice(t *testing.T) {
	c := newClub(t)
	lost, session := c.newAdmin(firstAdmin)
	replacement := newDevice()
	c.session(c.redeem(c.inviteAdmin(firstAdmin), replacement))

	c.wantStatus(c.do(http.MethodGet, "/api/users/me", session, nil), http.StatusUnauthorized)
	c.wantStatus(c.logIn(lost), http.StatusUnauthorized)
	c.wantStatus(c.logIn(replacement), http.StatusNoContent)
}

func TestLoginRejectsInvalidResponses(t *testing.T) {
	c := newClub(t)
	phone, _ := c.newAdmin(firstAdmin)

	otherSite := *phone
	otherSite.origin = "https://club.example.com.evil.test"
	c.wantStatus(c.logIn(&otherSite), http.StatusUnauthorized)

	otherDomain := *phone
	otherDomain.domain = "evil.test"
	c.wantStatus(c.logIn(&otherDomain), http.StatusUnauthorized)

	unlocked := *phone
	unlocked.authenticator.Options.UserNotVerified = true
	c.wantStatus(c.logIn(&unlocked), http.StatusUnauthorized)

	otherKey := *phone
	otherKey.credential.Key = virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2).Key
	c.wantStatus(c.logIn(&otherKey), http.StatusUnauthorized)

	unknownUser := *phone
	unknownUser.authenticator.Options.UserHandle = []byte("not-a-user\x00")
	c.wantStatus(c.logIn(&unknownUser), http.StatusUnauthorized)

	c.wantStatus(c.logIn(newDevice()), http.StatusUnauthorized)
	c.wantStatus(c.logIn(phone), http.StatusNoContent)
}

func TestLoginRejectsAClonedPasskey(t *testing.T) {
	c := newClub(t)
	phone, _ := c.newAdmin(firstAdmin)
	phone.credential.Counter = 10
	c.wantStatus(c.logIn(phone), http.StatusNoContent)
	phone.credential.Counter = 5
	c.wantStatus(c.logIn(phone), http.StatusUnauthorized)
}

func TestChallengeWorksOnceForItsPurposeAndExpires(t *testing.T) {
	c := newClub(t)
	phone, admin := c.newAdmin(firstAdmin)
	begin := func() dto.FinishLoginRequest {
		return phone.sign(c, decode[dto.CeremonyResponse](c, c.post("/api/auth/login/begin", "", nil), http.StatusOK))
	}

	used := begin()
	c.wantStatus(c.post("/api/auth/login/finish", "", used), http.StatusNoContent)
	c.wantStatus(c.post("/api/auth/login/finish", "", used), http.StatusUnauthorized)

	expired := begin()
	c.db.Exec("UPDATE auth_challenges SET expires_at = ?", time.Now().Add(-time.Second))
	c.wantStatus(c.post("/api/auth/login/finish", "", expired), http.StatusUnauthorized)

	login := begin()
	c.wantStatus(c.post("/api/users/me/passkeys/finish", admin, dto.RegisterPasskeyRequest{
		ChallengeID: login.ChallengeID, Credential: login.Credential, Name: "Phone",
	}), http.StatusBadRequest)
}

func TestSensitiveOperationsNeedARecentLogin(t *testing.T) {
	c := newClub(t)
	phone, admin := c.newAdmin(firstAdmin)
	id, _ := c.newMember(admin, "ana@example.com")
	stale := c.age(admin, 6*time.Minute)

	c.wantStatus(c.do(http.MethodGet, "/api/users", stale, nil), http.StatusOK)
	for _, request := range []struct{ method, path string }{
		{http.MethodPost, "/api/admin/users"},
		{http.MethodPut, "/api/admin/users/" + id},
		{http.MethodDelete, "/api/admin/users/" + id},
		{http.MethodPost, "/api/admin/users/" + id + "/invitation"},
		{http.MethodPost, "/api/users/me/passkeys/begin"},
		{http.MethodPost, "/api/users/me/passkeys/finish"},
		{http.MethodDelete, "/api/users/me/passkeys/" + id},
	} {
		w := c.do(request.method, request.path, stale, nil)
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"reason":"recent_login_required"`) {
			t.Errorf("%s %s = %d %s, want a recent login to be required", request.method, request.path, w.Code, w.Body)
		}
	}

	ceremony := decode[dto.CeremonyResponse](c, c.post("/api/auth/reauthentication/begin", stale, nil), http.StatusOK)
	fresh := c.session(c.post("/api/auth/login/finish", "", phone.sign(c, ceremony)))
	c.wantStatus(c.do(http.MethodDelete, "/api/admin/users/"+id, fresh, nil), http.StatusNoContent)
}

func TestReauthenticationRejectsThePasskeyOfAnotherUser(t *testing.T) {
	c := newClub(t)
	_, admin := c.newAdmin(firstAdmin)
	other, _ := c.newAdmin("other@example.com")
	ceremony := decode[dto.CeremonyResponse](c, c.post("/api/auth/reauthentication/begin", admin, nil), http.StatusOK)
	c.wantStatus(c.post("/api/auth/login/finish", "", other.sign(c, ceremony)), http.StatusUnauthorized)
}

func TestPasskeysCanBeAddedAndDeletedExceptTheLast(t *testing.T) {
	c := newClub(t)
	phone, admin := c.newAdmin(firstAdmin)
	laptop := newDevice()
	ceremony := decode[dto.CeremonyResponse](c, c.post("/api/users/me/passkeys/begin", admin, nil), http.StatusOK)
	added := decode[dto.PasskeyResponse](c, c.post("/api/users/me/passkeys/finish", admin, laptop.create(c, ceremony)), http.StatusCreated)
	c.wantStatus(c.logIn(laptop), http.StatusNoContent)

	list := func() []dto.PasskeyResponse {
		return decode[[]dto.PasskeyResponse](c, c.do(http.MethodGet, "/api/users/me/passkeys", admin, nil), http.StatusOK)
	}
	passkeys := list()
	if len(passkeys) != 2 || passkeys[1].ID != added.ID || passkeys[1].LastUsedAt == nil {
		t.Fatalf("passkeys = %+v, want the added one last, already used", passkeys)
	}

	_, other := c.newAdmin("other@example.com")
	c.wantStatus(c.do(http.MethodDelete, "/api/users/me/passkeys/"+added.ID, other, nil), http.StatusNotFound)
	c.wantStatus(c.do(http.MethodDelete, "/api/users/me/passkeys/"+added.ID, admin, nil), http.StatusNoContent)
	c.wantStatus(c.logIn(laptop), http.StatusUnauthorized)
	c.wantStatus(c.do(http.MethodDelete, "/api/users/me/passkeys/"+list()[0].ID, admin, nil), http.StatusConflict)
	c.wantStatus(c.logIn(phone), http.StatusNoContent)
}

func TestLastAdministratorKeepsTheirAccess(t *testing.T) {
	c := newClub(t)
	_, admin := c.newAdmin(firstAdmin)
	me := decode[dto.UserResponse](c, c.do(http.MethodGet, "/api/users/me", admin, nil), http.StatusOK)
	path := "/api/admin/users/" + me.ID
	var team model.Role
	c.db.First(&team, "name = ?", domain.RoleTeam)
	demote := func(token string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]uint64{"role_id": team.ID})
		return c.do(http.MethodPut, path, token, bytes.NewReader(body))
	}

	// Another administrator who has not used the invitation cannot log in yet
	c.inviteAdmin("pending@example.com")
	c.wantStatus(c.do(http.MethodDelete, path, admin, nil), http.StatusConflict)
	c.wantStatus(demote(admin), http.StatusConflict)

	c.newAdmin("other@example.com")
	c.wantStatus(demote(admin), http.StatusOK)
	c.wantStatus(c.do(http.MethodGet, "/api/users", admin, nil), http.StatusForbidden)
}

func TestDeletedUserLosesEveryAccess(t *testing.T) {
	c := newClub(t)
	_, admin := c.newAdmin(firstAdmin)
	id, invitation := c.newMember(admin, "ana@example.com")
	phone := newDevice()
	session := c.session(c.redeem(invitation, phone))
	pending := decode[dto.InvitationResponse](c, c.post("/api/admin/users/"+id+"/invitation", admin, nil), http.StatusCreated)

	c.wantStatus(c.do(http.MethodDelete, "/api/admin/users/"+id, admin, nil), http.StatusNoContent)
	c.wantStatus(c.do(http.MethodGet, "/api/users/me", session, nil), http.StatusUnauthorized)
	c.wantStatus(c.logIn(phone), http.StatusUnauthorized)
	c.wantStatus(c.post("/api/auth/invitations/begin", "", dto.BeginInvitationRequest{Token: c.invitationToken(pending.URL)}), http.StatusNotFound)
}

func TestInviteAdminPromotesAnExistingUser(t *testing.T) {
	c := newClub(t)
	_, admin := c.newAdmin(firstAdmin)
	c.newMember(admin, "ana@example.com")
	_, promoted := c.newAdmin("ana@example.com")
	c.wantStatus(c.do(http.MethodGet, "/api/users", promoted, nil), http.StatusOK)
}

func TestPublicPlayersLeaveOutPersonalData(t *testing.T) {
	c := newClub(t)
	player := &domain.Player{NickName: "Nick", Height: 180, Country: "CO", Foot: "R", Age: 16, SquadNumber: 9, Position: "del", Injured: true}
	if err := persistence.NewPlayerRepository(c.db).CreatePlayer(context.Background(), player); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/players", "/api/players?sort=age", "/api/players/1", "/api/players/nickname/Nick"} {
		w := c.do(http.MethodGet, path, "", nil)
		c.wantStatus(w, http.StatusOK)
		body := w.Body.String()
		if !strings.Contains(body, "Nick") {
			t.Errorf("%s = %s, want the player", path, body)
		}
		for _, private := range []string{`"age"`, `"injured"`, `"user`} {
			if strings.Contains(body, private) {
				t.Errorf("%s contains %s: %s", path, private, body)
			}
		}
	}
	c.wantStatus(c.do(http.MethodGet, "/api/admin/players", "", nil), http.StatusUnauthorized)
	_, admin := c.newAdmin(firstAdmin)
	if w := c.do(http.MethodGet, "/api/admin/players", admin, nil); !strings.Contains(w.Body.String(), `"age":16`) {
		t.Errorf("admin players = %s, want the age", w.Body)
	}
}

func TestLegacyAccountsAreRemovedOnlyOnDemand(t *testing.T) {
	c := newClub(t)
	_, admin := c.newAdmin(firstAdmin)
	fan := model.Role{Name: "fan"}
	if err := c.db.Create(&fan).Error; err != nil {
		t.Fatal(err)
	}
	user := model.User{Name: "Ana", LastName: "Diaz", Username: "fan@example.com", RoleID: fan.ID}
	if err := c.db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	c.db.Exec("ALTER TABLE players ADD COLUMN user_id char(36)")
	player := &domain.Player{NickName: "Nick", Height: 180, Country: "CO", Foot: "R", Age: 16, SquadNumber: 9, Position: "del"}
	if err := persistence.NewPlayerRepository(c.db).CreatePlayer(context.Background(), player); err != nil {
		t.Fatal(err)
	}
	c.db.Exec("UPDATE players SET user_id = ?", user.ID)
	c.wantStatus(c.post("/api/admin/users/"+user.ID+"/invitation", admin, nil), http.StatusBadRequest)

	want := orm.LegacyAccounts{Users: 1, Roles: 1, LinkedPlayers: 1}
	if found, err := orm.CountLegacyAccounts(c.db); err != nil || found != want {
		t.Fatalf("legacy accounts = %+v, %v; want %+v", found, err, want)
	}
	if err := orm.RemoveLegacyAccounts(c.db); err != nil {
		t.Fatal(err)
	}
	if found, err := orm.CountLegacyAccounts(c.db); err != nil || found != (orm.LegacyAccounts{}) {
		t.Errorf("legacy accounts after the removal = %+v, %v", found, err)
	}
	var users, players int64
	c.db.Model(&model.User{}).Count(&users)
	c.db.Model(&model.Player{}).Count(&players)
	if users != 1 || players != 1 {
		t.Errorf("%d users and %d players are left, want the admin and the player", users, players)
	}
}
