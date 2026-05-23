package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/repository"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrForbidden     = errors.New("forbidden")
	ErrVersionConflict = errors.New("version conflict — reload and retry")
)

type DeckService struct {
	deckRepo repository.DeckRepository
}

func NewDeckService(deckRepo repository.DeckRepository) *DeckService {
	return &DeckService{deckRepo: deckRepo}
}

type CreateDeckInput struct {
	Title       string
	Description *string
}

func (s *DeckService) Create(ctx context.Context, userID uuid.UUID, input CreateDeckInput) (*model.Deck, error) {
	deck := &model.Deck{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       input.Title,
		Description: input.Description,
		Status:      "private",
		Version:     1,
	}
	if err := s.deckRepo.Create(ctx, deck); err != nil {
		return nil, err
	}
	return deck, nil
}

func (s *DeckService) List(ctx context.Context, userID uuid.UUID, skip, limit int) ([]model.Deck, error) {
	return s.deckRepo.FindByUserID(ctx, userID, skip, limit)
}

func (s *DeckService) Get(ctx context.Context, userID, deckID uuid.UUID) (*model.Deck, error) {
	deck, err := s.deckRepo.FindByID(ctx, deckID)
	if err != nil {
		return nil, ErrNotFound
	}
	if deck.UserID != userID && deck.Status == "private" {
		return nil, ErrForbidden
	}
	return deck, nil
}

type UpdateDeckInput struct {
	Version     int
	Title       *string
	Description *string
	Status      *string
}

func (s *DeckService) Update(ctx context.Context, userID, deckID uuid.UUID, input UpdateDeckInput) (*model.Deck, error) {
	deck, err := s.deckRepo.FindByID(ctx, deckID)
	if err != nil {
		return nil, ErrNotFound
	}
	if deck.UserID != userID {
		return nil, ErrForbidden
	}
	if deck.Version != input.Version {
		return nil, ErrVersionConflict
	}

	if input.Title != nil {
		deck.Title = *input.Title
	}
	if input.Description != nil {
		deck.Description = input.Description
	}
	if input.Status != nil {
		deck.Status = *input.Status
	}
	deck.Version++
	deck.UpdatedAt = time.Now()

	if err := s.deckRepo.Update(ctx, deck); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, ErrVersionConflict
		}
		return nil, err
	}
	return deck, nil
}

func (s *DeckService) Delete(ctx context.Context, userID, deckID uuid.UUID) error {
	deck, err := s.deckRepo.FindByID(ctx, deckID)
	if err != nil {
		return ErrNotFound
	}
	if deck.UserID != userID {
		return ErrForbidden
	}
	return s.deckRepo.SoftDelete(ctx, deckID, userID)
}

func (s *DeckService) CardCount(ctx context.Context, deckID uuid.UUID) (int64, error) {
	return s.deckRepo.CountCards(ctx, deckID)
}
