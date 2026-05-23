package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

type reviewLogRepo struct {
	db *gorm.DB
}

func NewReviewLogRepository(db *gorm.DB) ReviewLogRepository {
	return &reviewLogRepo{db: db}
}

func (r *reviewLogRepo) Create(ctx context.Context, log *model.ReviewLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *reviewLogRepo) FindByCardID(ctx context.Context, cardID uuid.UUID) ([]model.ReviewLog, error) {
	var logs []model.ReviewLog
	err := r.db.WithContext(ctx).
		Where("card_id = ?", cardID).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}
