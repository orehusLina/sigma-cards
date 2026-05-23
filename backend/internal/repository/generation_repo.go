package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

type generationRepo struct {
	db *gorm.DB
}

func NewGenerationRepository(db *gorm.DB) GenerationRepository {
	return &generationRepo{db: db}
}

func (r *generationRepo) Create(ctx context.Context, gen *model.Generation) error {
	return r.db.WithContext(ctx).Create(gen).Error
}

func (r *generationRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Generation, error) {
	var gen model.Generation
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&gen).Error; err != nil {
		return nil, err
	}
	return &gen, nil
}

func (r *generationRepo) FindByUserID(ctx context.Context, userID uuid.UUID, skip, limit int) ([]model.Generation, error) {
	var gens []model.Generation
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(skip).Limit(limit).
		Find(&gens).Error
	return gens, err
}

func (r *generationRepo) Update(ctx context.Context, gen *model.Generation) error {
	return r.db.WithContext(ctx).Save(gen).Error
}

func (r *generationRepo) CreateGenerationCard(ctx context.Context, gc *model.GenerationCard) error {
	return r.db.WithContext(ctx).Create(gc).Error
}

func (r *generationRepo) FindCardsByGenerationID(ctx context.Context, generationID uuid.UUID) ([]model.GenerationCard, error) {
	var gcs []model.GenerationCard
	err := r.db.WithContext(ctx).
		Where("generation_id = ?", generationID).
		Order("position ASC").
		Find(&gcs).Error
	return gcs, err
}
