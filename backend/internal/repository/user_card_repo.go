package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

type userCardRepo struct {
	db *gorm.DB
}

func NewUserCardRepository(db *gorm.DB) UserCardRepository {
	return &userCardRepo{db: db}
}

func (r *userCardRepo) Create(ctx context.Context, uc *model.UserCard) error {
	return r.db.WithContext(ctx).Create(uc).Error
}

func (r *userCardRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.UserCard, error) {
	var uc model.UserCard
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&uc).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &uc, nil
}

func (r *userCardRepo) FindByUserAndCard(ctx context.Context, userID, cardID uuid.UUID) (*model.UserCard, error) {
	var uc model.UserCard
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND card_id = ?", userID, cardID).
		First(&uc).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &uc, nil
}

func (r *userCardRepo) FindDueCards(ctx context.Context, userID uuid.UUID, deckID *uuid.UUID, limit int) ([]model.UserCard, error) {
	q := r.db.WithContext(ctx).
		Joins("JOIN flashcards ON flashcards.id = user_cards.card_id AND flashcards.deleted_at IS NULL").
		Where("user_cards.user_id = ? AND user_cards.next_review <= now() AND flashcards.is_suspended = false", userID)

	if deckID != nil {
		q = q.Where("flashcards.deck_id = ?", *deckID)
	}

	var ucs []model.UserCard
	err := q.Order("user_cards.next_review ASC").Limit(limit).Find(&ucs).Error
	return ucs, err
}

func (r *userCardRepo) Update(ctx context.Context, uc *model.UserCard) error {
	result := r.db.WithContext(ctx).
		Model(uc).
		Where("id = ? AND version = ?", uc.ID, uc.Version-1).
		Updates(map[string]interface{}{
			"state":       uc.State,
			"stability":   uc.Stability,
			"difficulty":  uc.Difficulty,
			"reps":        uc.Reps,
			"lapses":      uc.Lapses,
			"next_review": uc.NextReview,
			"last_review": uc.LastReview,
			"version":     uc.Version,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrConflict
	}
	return nil
}
