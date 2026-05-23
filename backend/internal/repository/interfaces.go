package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type RefreshSessionRepository interface {
	Create(ctx context.Context, session *model.RefreshSession) error
	FindByTokenHash(ctx context.Context, hash string) (*model.RefreshSession, error)
	DeleteByTokenHash(ctx context.Context, hash string) error
	DeleteExpired(ctx context.Context) error
}

type DeckRepository interface {
	Create(ctx context.Context, deck *model.Deck) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Deck, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, skip, limit int) ([]model.Deck, error)
	Update(ctx context.Context, deck *model.Deck) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
	CountCards(ctx context.Context, deckID uuid.UUID) (int64, error)
}

type CardRepository interface {
	Create(ctx context.Context, card *model.Flashcard) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Flashcard, error)
	FindByDeckID(ctx context.Context, deckID uuid.UUID, skip, limit int) ([]model.Flashcard, error)
	Update(ctx context.Context, card *model.Flashcard) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type UserCardRepository interface {
	Create(ctx context.Context, uc *model.UserCard) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.UserCard, error)
	FindByUserAndCard(ctx context.Context, userID, cardID uuid.UUID) (*model.UserCard, error)
	FindDueCards(ctx context.Context, userID uuid.UUID, deckID *uuid.UUID, limit int) ([]model.UserCard, error)
	Update(ctx context.Context, uc *model.UserCard) error
}

type ReviewLogRepository interface {
	Create(ctx context.Context, log *model.ReviewLog) error
	FindByCardID(ctx context.Context, cardID uuid.UUID) ([]model.ReviewLog, error)
}

type GenerationRepository interface {
	Create(ctx context.Context, gen *model.Generation) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Generation, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, skip, limit int) ([]model.Generation, error)
	Update(ctx context.Context, gen *model.Generation) error
	CreateGenerationCard(ctx context.Context, gc *model.GenerationCard) error
	FindCardsByGenerationID(ctx context.Context, generationID uuid.UUID) ([]model.GenerationCard, error)
}

type ImageRepository interface {
	Create(ctx context.Context, img *model.Image) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Image, error)
	FindByObjectName(ctx context.Context, objectName string) (*model.Image, error)
}

// DueCardRow is the result of joining user_cards + flashcards.
type DueCardRow struct {
	UserCard   model.UserCard
	Flashcard  model.Flashcard
}

// GenerationWithCards is used internally when loading full generation details.
type GenerationWithCards struct {
	Generation model.Generation
	Cards      []GenerationCardDetail
}

type GenerationCardDetail struct {
	GenerationCard model.GenerationCard
	Flashcard      model.Flashcard
}

// CardStats holds card count for a deck.
type CardStats struct {
	DeckID uuid.UUID
	Count  int64
}

// Pagination helpers
type Page struct {
	Skip  int
	Limit int
}

// TimeRange for filtering
type TimeRange struct {
	From time.Time
	To   time.Time
}
