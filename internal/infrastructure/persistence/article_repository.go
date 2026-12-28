package persistence

import (
	"context"
	"errors"

	"github.com/EdwinRincon/browersfc-api/adapter/persistence"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
)

// ArticleRepositoryImpl implements domain.ArticleRepository interface.
type ArticleRepositoryImpl struct {
	db     *gorm.DB
	mapper *persistence.ArticlePersistenceMapper
}

// NewArticleRepository creates a new ArticleRepositoryImpl.
func NewArticleRepository(db *gorm.DB) *ArticleRepositoryImpl {
	return &ArticleRepositoryImpl{
		db:     db,
		mapper: persistence.NewArticlePersistenceMapper(),
	}
}

// GetArticleByID retrieves an article by its ID, preloading the Season.
func (ar *ArticleRepositoryImpl) GetArticleByID(ctx context.Context, id uint64) (*domain.Article, error) {
	var article model.Article
	result := ar.db.WithContext(ctx).
		Preload("Season").
		Where(whereID, id).
		First(&article)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return ar.mapper.ModelToDomain(&article), nil
}

// GetPaginatedArticles retrieves one page of the articles, of one season when there is a season ID.
func (ar *ArticleRepositoryImpl) GetPaginatedArticles(ctx context.Context, seasonID *uint64, sort string, order string, page int, pageSize int) ([]domain.Article, int64, error) {
	query := whereOptional(ar.db.WithContext(ctx), "season_id", seasonID)
	articles, total, err := findPage[model.Article](query, EntityArticle, sort, order, page, pageSize, "Season")
	return ar.mapper.ModelListToDomain(articles), total, err
}

func (ar *ArticleRepositoryImpl) CreateArticle(ctx context.Context, article *domain.Article) error {
	modelArticle := ar.mapper.DomainToModel(article)
	if err := ar.db.WithContext(ctx).Create(modelArticle).Error; err != nil {
		return translateWriteError(err)
	}

	*article = *ar.mapper.ModelToDomain(modelArticle)
	return nil
}

func (ar *ArticleRepositoryImpl) UpdateArticle(ctx context.Context, id uint64, article *domain.Article) error {
	modelArticle := ar.mapper.DomainToModel(article)
	err := ar.db.WithContext(ctx).
		Model(&model.Article{}).
		Where(whereID, id).
		Select("*").
		Updates(modelArticle).Error
	return translateWriteError(err)
}

func (ar *ArticleRepositoryImpl) DeleteArticle(ctx context.Context, id uint64) error {
	return ar.db.WithContext(ctx).Delete(&model.Article{}, whereID, id).Error
}
