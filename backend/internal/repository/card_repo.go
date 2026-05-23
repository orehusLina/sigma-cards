package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

// Sentinel errors shared across repository implementations.
var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("version conflict")
)

type cardRepo struct {
	db *gorm.DB
}

func NewCardRepository(db *gorm.DB) CardRepository {
	return &cardRepo{db: db}
}

func (r *cardRepo) Create(ctx context.Context, card *model.Flashcard) error {
	return r.db.WithContext(ctx).Create(card).Error
}

func (r *cardRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Flashcard, error) {
	var c model.Flashcard
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *cardRepo) FindByDeckID(ctx context.Context, deckID uuid.UUID, skip, limit int) ([]model.Flashcard, error) {
	var cards []model.Flashcard
	err := r.db.WithContext(ctx).
		Where("deck_id = ? AND deleted_at IS NULL", deckID).
		Order("position ASC, created_at ASC").
		Offset(skip).Limit(limit).
		Find(&cards).Error
	return cards, err
}

func (r *cardRepo) Update(ctx context.Context, card *model.Flashcard) error {
	result := r.db.WithContext(ctx).
		Model(card).
		Where("id = ? AND version = ? AND deleted_at IS NULL", card.ID, card.Version-1).
		Updates(map[string]interface{}{
			"content":      card.Content,
			"position":     card.Position,
			"is_suspended": card.IsSuspended,
			"version":      card.Version,
			"updated_at":   card.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrConflict
	}
	return nil
}

func (r *cardRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&model.Flashcard{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", gorm.Expr("now()"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
