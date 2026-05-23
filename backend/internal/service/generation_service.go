package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/sigmacards/backend/internal/kafka"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/repository"
	"go.uber.org/zap"
)

type GenerationService struct {
	genRepo      repository.GenerationRepository
	cardRepo     repository.CardRepository
	userCardRepo repository.UserCardRepository
	deckRepo     repository.DeckRepository
	producer     *kafka.Producer
	minioClient  *minio.Client
	bucket       string
	generateTopic string
	extractTopic  string
	responseTopic string
	logger        *zap.Logger
}

func NewGenerationService(
	genRepo repository.GenerationRepository,
	cardRepo repository.CardRepository,
	userCardRepo repository.UserCardRepository,
	deckRepo repository.DeckRepository,
	producer *kafka.Producer,
	minioClient *minio.Client,
	bucket string,
	generateTopic, extractTopic, responseTopic string,
	logger *zap.Logger,
) *GenerationService {
	return &GenerationService{
		genRepo:       genRepo,
		cardRepo:      cardRepo,
		userCardRepo:  userCardRepo,
		deckRepo:      deckRepo,
		producer:      producer,
		minioClient:   minioClient,
		bucket:        bucket,
		generateTopic: generateTopic,
		extractTopic:  extractTopic,
		responseTopic: responseTopic,
		logger:        logger,
	}
}

type StartGenerationInput struct {
	UserID         uuid.UUID
	DeckID         *uuid.UUID
	Text           string
	CardsCount     int
	GenerationMode string // "generate" or "extract"
}

func (s *GenerationService) StartTextGeneration(ctx context.Context, input StartGenerationInput) (*model.Generation, error) {
	gen := &model.Generation{
		ID:             uuid.New(),
		UserID:         input.UserID,
		DeckID:         input.DeckID,
		RequestedCount: input.CardsCount,
	}
	if err := s.genRepo.Create(ctx, gen); err != nil {
		return nil, err
	}

	// Upload text to MinIO.
	objectName := fmt.Sprintf("generations/%s/input.txt", gen.ID.String())
	textReader := bytes.NewReader([]byte(input.Text))
	_, err := s.minioClient.PutObject(ctx, s.bucket, objectName, textReader, int64(len(input.Text)),
		minio.PutObjectOptions{ContentType: "text/plain"})
	if err != nil {
		return nil, fmt.Errorf("minio upload: %w", err)
	}

	// Generate presigned URL for ML service to download.
	textURL, err := s.minioClient.PresignedGetObject(ctx, s.bucket, objectName, 2*time.Hour, nil)
	if err != nil {
		return nil, fmt.Errorf("presign: %w", err)
	}

	correlationID := uuid.New().String()
	msg := kafka.GenerateRequest{
		GenerationID:   gen.ID.String(),
		CorrelationID:  correlationID,
		TextURL:        textURL.String(),
		GenerationMode: input.GenerationMode,
		CardsCount:     input.CardsCount,
		ReplyTopic:     s.responseTopic,
	}
	if err := s.producer.Publish(ctx, s.generateTopic, correlationID, msg); err != nil {
		return nil, fmt.Errorf("kafka publish: %w", err)
	}

	return gen, nil
}

type StartPDFGenerationInput struct {
	UserID     uuid.UUID
	DeckID     *uuid.UUID
	PDFBytes   []byte
	CardsCount int
}

func (s *GenerationService) StartPDFGeneration(ctx context.Context, input StartPDFGenerationInput) (*model.Generation, error) {
	gen := &model.Generation{
		ID:             uuid.New(),
		UserID:         input.UserID,
		DeckID:         input.DeckID,
		RequestedCount: input.CardsCount,
	}
	if err := s.genRepo.Create(ctx, gen); err != nil {
		return nil, err
	}

	// Upload PDF to MinIO.
	objectName := fmt.Sprintf("generations/%s/input.pdf", gen.ID.String())
	pdfReader := bytes.NewReader(input.PDFBytes)
	_, err := s.minioClient.PutObject(ctx, s.bucket, objectName, pdfReader, int64(len(input.PDFBytes)),
		minio.PutObjectOptions{ContentType: "application/pdf"})
	if err != nil {
		return nil, fmt.Errorf("minio upload: %w", err)
	}

	// Generate presigned URL for the ML service.
	pdfURL, err := s.minioClient.PresignedGetObject(ctx, s.bucket, objectName, 2*time.Hour, nil)
	if err != nil {
		return nil, fmt.Errorf("presign: %w", err)
	}

	correlationID := uuid.New().String()
	msg := kafka.ExtractRequest{
		GenerationID:  gen.ID.String(),
		CorrelationID: correlationID,
		PDFURL:        pdfURL.String(),
		ReplyTopic:    s.responseTopic,
	}
	if err := s.producer.Publish(ctx, s.extractTopic, correlationID, msg); err != nil {
		return nil, fmt.Errorf("kafka publish: %w", err)
	}

	return gen, nil
}

func (s *GenerationService) List(ctx context.Context, userID uuid.UUID, skip, limit int) ([]model.Generation, error) {
	return s.genRepo.FindByUserID(ctx, userID, skip, limit)
}

func (s *GenerationService) Get(ctx context.Context, userID, genID uuid.UUID) (*model.Generation, error) {
	gen, err := s.genRepo.FindByID(ctx, genID)
	if err != nil {
		return nil, ErrNotFound
	}
	if gen.UserID != userID {
		return nil, ErrForbidden
	}
	return gen, nil
}

func (s *GenerationService) GetCards(ctx context.Context, generationID uuid.UUID) ([]model.GenerationCard, error) {
	return s.genRepo.FindCardsByGenerationID(ctx, generationID)
}

// HandleGenerateResponse processes a Kafka response from the ML service and saves cards.
func (s *GenerationService) HandleGenerateResponse(ctx context.Context, payload *kafka.GenerateResponsePayload) error {
	genID, err := uuid.Parse(payload.GenerationID)
	if err != nil {
		return fmt.Errorf("invalid generation_id: %w", err)
	}

	gen, err := s.genRepo.FindByID(ctx, genID)
	if err != nil {
		return fmt.Errorf("generation not found: %w", err)
	}

	now := time.Now()
	for i, mlCard := range payload.Cards {
		content := model.CardContent{
			Front: mlBlocksToBlocks(mlCard.Front),
			Back:  mlBlocksToBlocks(mlCard.Back),
		}
		contentJSON, err := json.Marshal(content)
		if err != nil {
			s.logger.Error("marshal card content", zap.Error(err))
			continue
		}

		if gen.DeckID == nil {
			s.logger.Warn("generation has no deck_id, skipping card save")
			continue
		}
		card := &model.Flashcard{
			ID:       uuid.New(),
			DeckID:   *gen.DeckID,
			Content:  contentJSON,
			Position: i,
			Version:  1,
		}

		if err := s.cardRepo.Create(ctx, card); err != nil {
			s.logger.Error("create card from generation", zap.Error(err))
			continue
		}

		// Create user_card for the deck owner.
		deck, err := s.deckRepo.FindByID(ctx, *gen.DeckID)
		if err == nil {
			uc := &model.UserCard{
				ID:         uuid.New(),
				UserID:     deck.UserID,
				CardID:     card.ID,
				State:      0,
				NextReview: now,
				Version:    1,
			}
			_ = s.userCardRepo.Create(ctx, uc)
		}

		gc := &model.GenerationCard{
			ID:           uuid.New(),
			GenerationID: genID,
			CardID:       card.ID,
			Position:     i,
		}
		_ = s.genRepo.CreateGenerationCard(ctx, gc)
	}

	gen.GeneratedCount = len(payload.Cards)
	gen.CompletedAt = &now
	return s.genRepo.Update(ctx, gen)
}

func mlBlocksToBlocks(mlBlocks []kafka.MLBlock) []model.Block {
	blocks := make([]model.Block, 0, len(mlBlocks))
	for _, b := range mlBlocks {
		blocks = append(blocks, model.Block{
			ID:      b.ID,
			Type:    b.Type,
			Content: b.Content,
		})
	}
	return blocks
}
