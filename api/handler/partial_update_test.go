package handler

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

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

// A field that is not in the request keeps its value; null removes it.
func TestUpdateTellsNullFromOmitted(t *testing.T) {
	birthdate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	const userID = "7d444840-9dc0-11d1-b245-5ffdce74fad2"

	// Each case returns a function that sends a body and reports whether the field still has a value.
	tests := []struct {
		name, field string
		update      func(t *testing.T, body string) bool
	}{
		{"player birth date", "birth_date", func(t *testing.T, body string) bool {
			repo, h := newPlayerFixture()
			repo.stored.BirthDate = &birthdate
			requireOK(t, serve(http.MethodPut, "/p/:id", "/p/7", body, h.UpdatePlayer).Code)
			return repo.stored.BirthDate != nil
		}},
		{"user birthdate", "birthdate", func(t *testing.T, body string) bool {
			repo := &editableUser{stored: domain.User{ID: userID, Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1, Birthdate: &birthdate}}
			h := newTestUserHandler(repo)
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
		ID: 7, NickName: "Nick", Height: 180, Country: "ES", SecondaryCountry: "CO", Foot: "R",
		Position: "del", CareerSummary: "Summary",
	}}
	return repo, NewPlayerHandler(domainservice.NewPlayerDomainService(repo), nil)
}

func TestUpdatePlayerAppliesInjuredAndEmptyValues(t *testing.T) {
	repo, h := newPlayerFixture()

	w := serve(http.MethodPut, "/players/:id", "/players/7", `{"injured":true,"career_summary":"","secondary_country_iso2":""}`, h.UpdatePlayer)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	got := repo.stored
	if !got.Injured || got.CareerSummary != "" || got.SecondaryCountry != "" {
		t.Errorf("request not applied: %+v", got)
	}
	if got.NickName != "Nick" || got.Height != 180 {
		t.Errorf("omitted fields changed: %+v", got)
	}

	serve(http.MethodPut, "/players/:id", "/players/7", `{"injured":false}`, h.UpdatePlayer)
	if repo.stored.Injured {
		t.Error("injured was not set back to false")
	}
}

func TestCreatePlayerKeepsBirthDateAndInjured(t *testing.T) {
	repo, h := newPlayerFixture()
	body := `{"nick_name":"New","height":180,"country_iso2":"ES","foot":"R","birth_date":"2000-02-29T00:00:00Z","position":"del","injured":true}`

	w := serve(http.MethodPost, "/players", "/players", body, h.CreatePlayer)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body)
	}
	if repo.stored.BirthDate == nil || repo.stored.BirthDate.Day() != 29 || !repo.stored.Injured {
		t.Errorf("stored = %+v, want the birth date and injured", repo.stored)
	}
}

func TestUpdateUserRemovesImages(t *testing.T) {
	const id = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	repo := &editableUser{stored: domain.User{ID: id, Name: "Ana", LastName: "Diaz", Username: "ana@example.com", RoleID: 1, ImgProfile: "https://example.com/a.png", ImgBanner: "https://example.com/b.png"}}
	h := newTestUserHandler(repo)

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
