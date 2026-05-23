package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/repository"
)

type CardService struct {
	cardRepo     repository.CardRepository
	deckRepo     repository.DeckRepository
	userCardRepo repository.UserCardRepository
}

func NewCardService(
	cardRepo repository.CardRepository,
	deckRepo repository.DeckRepository,
	userCardRepo repository.UserCardRepository,
) *CardService {
	return &CardService{
		cardRepo:     cardRepo,
		deckRepo:     deckRepo,
		userCardRepo: userCardRepo,
	}
}

type CreateCardInput struct {
	DeckID   uuid.UUID
	SourceID *uuid.UUID
	Content  model.CardContent
	Position *int
}

func (s *CardService) Create(ctx context.Context, userID uuid.UUID, input CreateCardInput) (*model.Flashcard, error) {
	// Verify deck ownership.
	deck, err := s.deckRepo.FindByID(ctx, input.DeckID)
	if err != nil {
		return nil, ErrNotFound
	}
	if deck.UserID != userID {
		return nil, ErrForbidden
	}

	contentJSON, err := json.Marshal(input.Content)
	if err != nil {
		return nil, err
	}

	pos := 0
	if input.Position != nil {
		pos = *input.Position
	}

	card := &model.Flashcard{
		ID:       uuid.New(),
		DeckID:   input.DeckID,
		SourceID: input.SourceID,
		Content:  contentJSON,
		Position: pos,
		Version:  1,
	}
	if err := s.cardRepo.Create(ctx, card); err != nil {
		return nil, err
	}

	// Create a UserCard entry for the creator (FSRS state = New).
	now := time.Now()
	uc := &model.UserCard{
		ID:         uuid.New(),
		UserID:     userID,
		CardID:     card.ID,
		State:      0,
		Stability:  0,
		Difficulty: 0,
		Reps:       0,
		Lapses:     0,
		NextReview: now,
		Version:    1,
	}
	if err := s.userCardRepo.Create(ctx, uc); err != nil {
		// Non-fatal: card was created, user_card creation failed.
		// Log but don't return error.
		_ = err
	}

	return card, nil
}

func (s *CardService) List(ctx context.Context, userID, deckID uuid.UUID, skip, limit int) ([]model.Flashcard, error) {
	// Verify deck access.
	deck, err := s.deckRepo.FindByID(ctx, deckID)
	if err != nil {
		return nil, ErrNotFound
	}
	if deck.UserID != userID && deck.Status == "private" {
		return nil, ErrForbidden
	}
	return s.cardRepo.FindByDeckID(ctx, deckID, skip, limit)
}

func (s *CardService) Get(ctx context.Context, userID, cardID uuid.UUID) (*model.Flashcard, error) {
	card, err := s.cardRepo.FindByID(ctx, cardID)
	if err != nil {
		return nil, ErrNotFound
	}
	// Check deck ownership or public status.
	deck, err := s.deckRepo.FindByID(ctx, card.DeckID)
	if err != nil {
		return nil, ErrNotFound
	}
	if deck.UserID != userID && deck.Status == "private" {
		return nil, ErrForbidden
	}
	return card, nil
}

type UpdateCardInput struct {
	Version     int
	Content     *model.CardContent
	Position    *int
	IsSuspended *bool
}

func (s *CardService) Update(ctx context.Context, userID, cardID uuid.UUID, input UpdateCardInput) (*model.Flashcard, error) {
	card, err := s.cardRepo.FindByID(ctx, cardID)
	if err != nil {
		return nil, ErrNotFound
	}
	deck, err := s.deckRepo.FindByID(ctx, card.DeckID)
	if err != nil {
		return nil, ErrNotFound
	}
	if deck.UserID != userID {
		return nil, ErrForbidden
	}
	if card.Version != input.Version {
		return nil, ErrVersionConflict
	}

	if input.Content != nil {
		contentJSON, err := json.Marshal(input.Content)
		if err != nil {
			return nil, err
		}
		card.Content = contentJSON
	}
	if input.Position != nil {
		card.Position = *input.Position
	}
	if input.IsSuspended != nil {
		card.IsSuspended = *input.IsSuspended
	}
	card.Version++
	card.UpdatedAt = time.Now()

	if err := s.cardRepo.Update(ctx, card); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, ErrVersionConflict
		}
		return nil, err
	}
	return card, nil
}

func (s *CardService) Delete(ctx context.Context, userID, cardID uuid.UUID) error {
	card, err := s.cardRepo.FindByID(ctx, cardID)
	if err != nil {
		return ErrNotFound
	}
	deck, err := s.deckRepo.FindByID(ctx, card.DeckID)
	if err != nil {
		return ErrNotFound
	}
	if deck.UserID != userID {
		return ErrForbidden
	}
	return s.cardRepo.SoftDelete(ctx, cardID)
}
