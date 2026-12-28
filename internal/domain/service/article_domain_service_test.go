package service

import (
	"context"
	"errors"
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// noSeasons is a season repository in which every lookup misses.
type noSeasons struct{ domain.SeasonRepository }

func (noSeasons) GetSeasonByID(context.Context, uint64) (*domain.Season, error) { return nil, nil }

type articleStore struct {
	domain.ArticleRepository
	writes int
}

func (s *articleStore) CreateArticle(context.Context, *domain.Article) error {
	s.writes++
	return nil
}

func (s *articleStore) UpdateArticle(context.Context, uint64, *domain.Article) error {
	s.writes++
	return nil
}

func (s *articleStore) GetArticleByID(_ context.Context, id uint64) (*domain.Article, error) {
	return &domain.Article{ID: id, SeasonID: 1}, nil
}

func (s *articleStore) GetArticlesBySeasonID(context.Context, uint64, string, string, int, int) ([]domain.Article, int64, error) {
	return nil, 0, nil
}

func TestArticleServiceRejectsMissingSeason(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(*ArticleDomainService) error
	}{
		{"create", func(s *ArticleDomainService) error {
			return s.CreateArticle(ctx, &domain.Article{SeasonID: 999})
		}},
		{"update", func(s *ArticleDomainService) error {
			_, err := s.UpdateArticle(ctx, 1, &domain.Article{SeasonID: 999})
			return err
		}},
		{"list by season", func(s *ArticleDomainService) error {
			_, _, err := s.GetArticlesBySeasonID(ctx, 999, "date", "asc", 0, 10)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &articleStore{}
			err := tt.call(NewArticleDomainService(store, noSeasons{}))
			if !errors.Is(err, domain.ErrSeasonNotFound) {
				t.Errorf("error = %v, want ErrSeasonNotFound", err)
			}
			if store.writes != 0 {
				t.Error("article was written despite the missing season")
			}
		})
	}
}
