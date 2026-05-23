package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"gorm.io/gorm"
)

type imageRepo struct {
	db *gorm.DB
}

func NewImageRepository(db *gorm.DB) ImageRepository {
	return &imageRepo{db: db}
}

func (r *imageRepo) Create(ctx context.Context, img *model.Image) error {
	return r.db.WithContext(ctx).Create(img).Error
}

func (r *imageRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Image, error) {
	var img model.Image
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&img).Error; err != nil {
		return nil, err
	}
	return &img, nil
}

func (r *imageRepo) FindByObjectName(ctx context.Context, objectName string) (*model.Image, error) {
	var img model.Image
	if err := r.db.WithContext(ctx).Where("object_name = ?", objectName).First(&img).Error; err != nil {
		return nil, err
	}
	return &img, nil
}
