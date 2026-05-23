package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).Where("email = ? AND deleted_at IS NULL", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// ─── Refresh sessions ─────────────────────────────────────────────────────────

type refreshSessionRepo struct {
	db *gorm.DB
}

func NewRefreshSessionRepository(db *gorm.DB) RefreshSessionRepository {
	return &refreshSessionRepo{db: db}
}

func (r *refreshSessionRepo) Create(ctx context.Context, session *model.RefreshSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *refreshSessionRepo) FindByTokenHash(ctx context.Context, hash string) (*model.RefreshSession, error) {
	var s model.RefreshSession
	if err := r.db.WithContext(ctx).Where("token_hash = ?", hash).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *refreshSessionRepo) DeleteByTokenHash(ctx context.Context, hash string) error {
	return r.db.WithContext(ctx).Where("token_hash = ?", hash).Delete(&model.RefreshSession{}).Error
}

func (r *refreshSessionRepo) DeleteExpired(ctx context.Context) error {
	return r.db.WithContext(ctx).Where("expires_at < NOW()").Delete(&model.RefreshSession{}).Error
}
