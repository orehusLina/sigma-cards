package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

type deckRepo struct {
	db *gorm.DB
}

func NewDeckRepository(db *gorm.DB) DeckRepository {
	return &deckRepo{db: db}
}

func (r *deckRepo) Create(ctx context.Context, deck *model.Deck) error {
	return r.db.WithContext(ctx).Create(deck).Error
}

func (r *deckRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Deck, error) {
	var d model.Deck
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *deckRepo) FindByUserID(ctx context.Context, userID uuid.UUID, skip, limit int) ([]model.Deck, error) {
	var decks []model.Deck
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Offset(skip).Limit(limit).
		Find(&decks).Error
	return decks, err
}

func (r *deckRepo) Update(ctx context.Context, deck *model.Deck) error {
	// Optimistic locking: only update if version matches, then increment.
	result := r.db.WithContext(ctx).
		Model(deck).
		Where("id = ? AND version = ? AND deleted_at IS NULL", deck.ID, deck.Version-1).
		Updates(map[string]interface{}{
			"title":       deck.Title,
			"description": deck.Description,
			"status":      deck.Status,
			"version":     deck.Version,
			"updated_at":  deck.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrConflict
	}
	return nil
}

func (r *deckRepo) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&model.Deck{}).
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, userID).
		Update("deleted_at", gorm.Expr("now()"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *deckRepo) CountCards(ctx context.Context, deckID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Flashcard{}).
		Where("deck_id = ? AND deleted_at IS NULL", deckID).
		Count(&count).Error
	return count, err
}
