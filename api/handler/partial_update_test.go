package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

func ptr[T any](v T) *T { return &v }

func decodeData[T any](t *testing.T, body []byte) T {
	t.Helper()
	var response struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return response.Data
}

type fakeSeasons struct{ domain.SeasonRepository }

func (fakeSeasons) GetSeasonByID(_ context.Context, id uint64) (*domain.Season, error) {
	return &domain.Season{ID: id}, nil
}

type fakePlayers struct {
	domain.PlayerRepository
	stored domain.Player
}

func (f *fakePlayers) GetPlayerByID(context.Context, uint64) (*domain.Player, error) {
	p := f.stored
	return &p, nil
}

func (f *fakePlayers) GetPlayerByNickName(context.Context, string) (*domain.Player, error) {
	return nil, nil
}

func (f *fakePlayers) UpdatePlayer(_ context.Context, _ uint64, p *domain.Player) error {
	f.stored = *p
	return nil
}

func (f *fakePlayers) CreatePlayer(_ context.Context, p *domain.Player) error {
	f.stored = *p
	return nil
}

type fakePlayerTeams struct {
	domain.PlayerTeamRepository
	stored domain.PlayerTeam
}

func (f *fakePlayerTeams) CheckOverlappingDates(context.Context, domain.OverlapCheckData) (bool, error) {
	return false, nil
}

func (f *fakePlayerTeams) Create(_ context.Context, pt *domain.PlayerTeam) error {
	f.stored = *pt
	return nil
}

func (f *fakePlayerTeams) GetPlayerTeamByID(context.Context, uint64) (*domain.PlayerTeam, error) {
	pt := f.stored
	return &pt, nil
}

func (f *fakePlayerTeams) UpdatePlayerTeam(_ context.Context, pt *domain.PlayerTeam) error {
	f.stored = *pt
	return nil
}

func newPlayerTeamFixture() (*fakePlayerTeams, *PlayerTeamHandler) {
	repo := &fakePlayerTeams{}
	return repo, NewPlayerTeamHandler(domainservice.NewPlayerTeamDomainService(repo, &fakePlayers{}, fakeTeams{}, fakeSeasons{}))
}

func TestCreatePlayerTeamKeepsDates(t *testing.T) {
	repo, h := newPlayerTeamFixture()
	body := `{"player_id":1,"team_id":2,"season_id":3,"start_date":"2025-09-01T00:00:00Z","end_date":"2026-06-30T00:00:00Z"}`

	w := serve(http.MethodPost, "/player-teams", "/player-teams", body, h.CreatePlayerTeam)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	if want := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC); !repo.stored.StartDate.Equal(want) {
		t.Errorf("start date = %v, want %v", repo.stored.StartDate, want)
	}
	if want := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC); repo.stored.EndDate == nil || !repo.stored.EndDate.Equal(want) {
		t.Errorf("end date = %v, want %v", repo.stored.EndDate, want)
	}
}

func TestPlayerTeamRejectsEndBeforeStart(t *testing.T) {
	const dates = `"start_date":"2026-09-01T00:00:00Z","end_date":"2025-06-30T00:00:00Z"}`
	repo, h := newPlayerTeamFixture()

	w := serve(http.MethodPost, "/player-teams", "/player-teams", `{"player_id":1,"team_id":2,"season_id":3,`+dates, h.CreatePlayerTeam)
	if w.Code != http.StatusBadRequest {
		t.Errorf("create status = %d, want 400; body: %s", w.Code, w.Body)
	}

	repo.stored = domain.PlayerTeam{ID: 7, PlayerID: 1, TeamID: 2, SeasonID: 3, StartDate: time.Now()}
	w = serve(http.MethodPut, "/player-teams/:id", "/player-teams/7", `{`+dates, h.UpdatePlayerTeam)
	if w.Code != http.StatusBadRequest {
		t.Errorf("update status = %d, want 400; body: %s", w.Code, w.Body)
	}
}

// A field that is not in the request keeps its value; null removes it.
func TestUpdateTellsNullFromOmitted(t *testing.T) {
	end := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
	birthdate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	const userID = "7d444840-9dc0-11d1-b245-5ffdce74fad2"

	// Each case returns a function that sends a body and reports whether the field still has a value.
	tests := []struct {
		name, field string
		update      func(t *testing.T, body string) bool
	}{
		{"match MVP", "mvp_player_id", func(t *testing.T, body string) bool {
			repo := &fakeMatches{stored: domain.Match{ID: 7, MVPPlayerID: ptr(uint64(4))}}
			h := NewMatchHandler(domainservice.NewMatchDomainService(repo))
			requireOK(t, serve(http.MethodPut, "/m/:id", "/m/7", body, h.UpdateMatch).Code)
			return repo.stored.MVPPlayerID != nil
		}},
		{"player team end date", "end_date", func(t *testing.T, body string) bool {
			repo, h := newPlayerTeamFixture()
			repo.stored = domain.PlayerTeam{ID: 7, PlayerID: 1, TeamID: 2, SeasonID: 3, StartDate: end.AddDate(-1, 0, 0), EndDate: &end}
			requireOK(t, serve(http.MethodPut, "/pt/:id", "/pt/7", body, h.UpdatePlayerTeam).Code)
			return repo.stored.EndDate != nil
		}},
		{"player stat team", "team_id", func(t *testing.T, body string) bool {
			repo, h := newPlayerStatsFixture()
			repo.stored.TeamID = ptr(uint64(3))
			requireOK(t, serve(http.MethodPut, "/ps/:id", "/ps/7", body, h.UpdatePlayerStat).Code)
			return repo.stored.TeamID != nil
		}},
		{"player user", "user_id", func(t *testing.T, body string) bool {
			repo, h := newPlayerFixture()
			requireOK(t, serve(http.MethodPut, "/p/:id", "/p/7", body, h.UpdatePlayer).Code)
			return repo.stored.UserID != nil
		}},
		{"team next match", "next_match_id", func(t *testing.T, body string) bool {
			repo := &editableTeam{stored: domain.Team{ID: 7, FullName: "Browers", ShortName: "BFC", PrimaryColor: "#000000", SecondaryColor: "#ffffff", Shield: "https://example.com/s.png", NextMatchID: ptr(uint64(9))}}
			h := NewTeamHandler(domainservice.NewTeamDomainService(repo))
			requireOK(t, serve(http.MethodPut, "/t/:id", "/t/7", body, h.UpdateTeam).Code)
			return repo.stored.NextMatchID != nil
		}},
		{"user birthdate", "birthdate", func(t *testing.T, body string) bool {
			repo := &editableUser{stored: domain.User{ID: userID, Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1, Birthdate: &birthdate}}
			h := newTestUserHandler(repo, nil)
			requireOK(t, serve(http.MethodPut, "/u/:id", "/u/"+userID, body, h.UpdateUser).Code)
			return repo.stored.Birthdate != nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.update(t, `{}`) {
				t.Error("an omitted field lost its value")
			}
			if tt.update(t, `{"`+tt.field+`":null}`) {
				t.Error("null did not remove the value")
			}
		})
	}
}

func requireOK(t *testing.T, status int) {
	t.Helper()
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
}

type editableTeam struct {
	domain.TeamRepository
	stored domain.Team
}

func (f *editableTeam) GetTeamByID(context.Context, uint64) (*domain.Team, error) {
	team := f.stored
	return &team, nil
}

func (f *editableTeam) UpdateTeam(_ context.Context, team *domain.Team) error {
	f.stored = *team
	return nil
}

type editableUser struct {
	domain.UserRepository
	stored domain.User
}

func (f *editableUser) GetUserByID(context.Context, string) (*domain.User, error) {
	user := f.stored
	return &user, nil
}

func (f *editableUser) UpdateUser(_ context.Context, _ string, user *domain.User) error {
	f.stored = *user
	return nil
}

func newPlayerFixture() (*fakePlayers, *PlayerHandler) {
	repo := &fakePlayers{stored: domain.Player{
		ID: 7, NickName: "Nick", Height: 180, Country: "ES", SecondaryCountry: "CO", Foot: "R", Age: 20,
		SquadNumber: 9, Rating: 80, Goals: 5, Position: "del", CareerSummary: "Summary", UserID: ptr("user"),
	}}
	return repo, NewPlayerHandler(domainservice.NewPlayerDomainService(repo))
}

func TestUpdatePlayerAppliesInjuredZeroAndEmptyValues(t *testing.T) {
	repo, h := newPlayerFixture()

	w := serve(http.MethodPut, "/players/:id", "/players/7", `{"injured":true,"rating":0,"career_summary":"","secondary_country_iso2":""}`, h.UpdatePlayer)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	got := repo.stored
	if !got.Injured || got.Rating != 0 || got.CareerSummary != "" || got.SecondaryCountry != "" {
		t.Errorf("request not applied: %+v", got)
	}
	if got.NickName != "Nick" || got.Goals != 5 || got.UserID == nil {
		t.Errorf("omitted fields changed: %+v", got)
	}

	serve(http.MethodPut, "/players/:id", "/players/7", `{"injured":false}`, h.UpdatePlayer)
	if repo.stored.Injured {
		t.Error("injured was not set back to false")
	}
}

func TestCreatePlayerKeepsRatingAndInjured(t *testing.T) {
	repo, h := newPlayerFixture()
	body := `{"nick_name":"New","height":180,"country_iso2":"ES","foot":"R","age":20,"squad_number":9,"position":"del","rating":70,"injured":true}`

	w := serve(http.MethodPost, "/players", "/players", body, h.CreatePlayer)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	if repo.stored.Rating != 70 || !repo.stored.Injured {
		t.Errorf("stored = %+v, want rating 70 and injured", repo.stored)
	}
}

func TestUpdateUserRemovesImages(t *testing.T) {
	const id = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	repo := &editableUser{stored: domain.User{ID: id, Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1, ImgProfile: "https://example.com/a.png", ImgBanner: "https://example.com/b.png"}}
	h := newTestUserHandler(repo, nil)

	w := serve(http.MethodPut, "/users/:id", "/users/"+id, `{"img_profile":""}`, h.UpdateUser)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	if repo.stored.ImgProfile != "" || repo.stored.ImgBanner == "" {
		t.Errorf("images = %q and %q, want only the profile image removed", repo.stored.ImgProfile, repo.stored.ImgBanner)
	}
	if w := serve(http.MethodPut, "/users/:id", "/users/"+id, `{"img_profile":"nope"}`, h.UpdateUser); w.Code != http.StatusBadRequest {
		t.Errorf("invalid URL: status = %d, want 400", w.Code)
	}
}

type editableArticle struct {
	domain.ArticleRepository
	stored domain.Article
}

func (f *editableArticle) GetArticleByID(context.Context, uint64) (*domain.Article, error) {
	article := f.stored
	return &article, nil
}

func (f *editableArticle) UpdateArticle(_ context.Context, _ uint64, article *domain.Article) error {
	f.stored = *article
	return nil
}

func TestUpdateArticleRemovesBanner(t *testing.T) {
	repo := &editableArticle{stored: domain.Article{ID: 7, Title: "Title", ImgBanner: "https://example.com/b.png", SeasonID: 1}}
	h := NewArticleHandler(domainservice.NewArticleDomainService(repo, fakeSeasons{}))

	w := serve(http.MethodPut, "/articles/:id", "/articles/7", `{"img_banner":""}`, h.UpdateArticle)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	if repo.stored.ImgBanner != "" || repo.stored.Title != "Title" {
		t.Errorf("stored = %+v, want only the banner removed", repo.stored)
	}
}

func TestPlayerStatResponseIncludesRelations(t *testing.T) {
	repo, h := newPlayerStatsFixture()
	repo.stored.TeamID = ptr(uint64(3))
	repo.stored.Player = &domain.Player{ID: 1, NickName: "Nick"}
	repo.stored.Match = &domain.Match{ID: 1, Location: "Home Ground"}
	repo.stored.Season = &domain.Season{ID: 1, Year: 2025}
	repo.stored.Team = &domain.Team{ID: 3, ShortName: "BFC"}

	w := serve(http.MethodGet, "/player-stats/:id", "/player-stats/7", "", h.GetPlayerStatByID)
	got := decodeData[dto.PlayerStatResponse](t, w.Body.Bytes())
	if got.PlayerID != 1 || got.MatchID != 1 || got.SeasonID != 1 || got.TeamID == nil || *got.TeamID != 3 {
		t.Errorf("IDs are missing: %s", w.Body)
	}
	if got.Player.NickName != "Nick" || got.Match.Location != "Home Ground" || got.Season.Year != 2025 || got.Team == nil || got.Team.ShortName != "BFC" {
		t.Errorf("relations are missing: %s", w.Body)
	}
}

func (f *fakePlayerStats) CreatePlayerStat(context.Context, *domain.PlayerStat) error {
	return domain.ErrRecordAlreadyExists
}

func TestCreatePlayerStatReportsDuplicate(t *testing.T) {
	h := NewPlayerStatsHandler(domainservice.NewPlayerStatsDomainService(&fakePlayerStats{}, &fakePlayers{}, &fakeMatches{}, fakeSeasons{}, fakeTeams{}))

	w := serve(http.MethodPost, "/player-stats", "/player-stats", `{"player_id":1,"match_id":1,"season_id":1}`, h.CreatePlayerStat)
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409; body: %s", w.Code, w.Body)
	}
}
