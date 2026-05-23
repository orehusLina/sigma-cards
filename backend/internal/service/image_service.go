package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/repository"
)

type ImageService struct {
	imageRepo   repository.ImageRepository
	minioClient *minio.Client
	bucket      string
	presignTTL  time.Duration
}

func NewImageService(
	imageRepo repository.ImageRepository,
	minioClient *minio.Client,
	bucket string,
	presignTTLSec int,
) *ImageService {
	return &ImageService{
		imageRepo:   imageRepo,
		minioClient: minioClient,
		bucket:      bucket,
		presignTTL:  time.Duration(presignTTLSec) * time.Second,
	}
}

type InitiateUploadInput struct {
	ContentType string
}

type InitiateUploadResult struct {
	ImageID         uuid.UUID         `json:"image_id"`
	UploadURL       string            `json:"upload_url"`
	ObjectName      string            `json:"object_name"`
	ExpiresIn       int               `json:"expires_in"`
	Method          string            `json:"method"`
	UploadFields    map[string]string `json:"upload_fields"`
	RequiredHeaders map[string]string `json:"required_headers"`
}

func (s *ImageService) InitiateUpload(ctx context.Context, userID uuid.UUID, input InitiateUploadInput) (*InitiateUploadResult, error) {
	imageID := uuid.New()
	objectName := fmt.Sprintf("images/%s/%s", userID.String(), imageID.String())

	img := &model.Image{
		ID:          imageID,
		UserID:      userID,
		ObjectName:  objectName,
		ContentType: input.ContentType,
	}
	if err := s.imageRepo.Create(ctx, img); err != nil {
		return nil, err
	}

	// Generate a presigned PUT URL.
	presignedURL, err := s.minioClient.PresignedPutObject(ctx, s.bucket, objectName, s.presignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign: %w", err)
	}

	return &InitiateUploadResult{
		ImageID:    imageID,
		UploadURL:  presignedURL.String(),
		ObjectName: objectName,
		ExpiresIn:  int(s.presignTTL.Seconds()),
		Method:     "PUT",
		UploadFields: map[string]string{},
		RequiredHeaders: map[string]string{
			"Content-Type": input.ContentType,
		},
	}, nil
}

// ResolveImageURL returns the presigned GET URL for an image by object name.
func (s *ImageService) ResolveImageURL(ctx context.Context, objectName string) (string, error) {
	u, err := s.minioClient.PresignedGetObject(ctx, s.bucket, objectName, s.presignTTL, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
