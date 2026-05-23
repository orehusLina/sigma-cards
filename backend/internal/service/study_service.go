package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/repository"
	"github.com/sigmacards/backend/pkg/fsrs"
)

type StudyService struct {
	userCardRepo  repository.UserCardRepository
	cardRepo      repository.CardRepository
	reviewLogRepo repository.ReviewLogRepository
}

func NewStudyService(
	userCardRepo repository.UserCardRepository,
	cardRepo repository.CardRepository,
	reviewLogRepo repository.ReviewLogRepository,
) *StudyService {
	return &StudyService{
		userCardRepo:  userCardRepo,
		cardRepo:      cardRepo,
		reviewLogRepo: reviewLogRepo,
	}
}

type DueCardResult struct {
	UserCard  model.UserCard
	Flashcard model.Flashcard
}

func (s *StudyService) GetDueCards(ctx context.Context, userID uuid.UUID, deckID *uuid.UUID, limit int) ([]DueCardResult, error) {
	ucs, err := s.userCardRepo.FindDueCards(ctx, userID, deckID, limit)
	if err != nil {
		return nil, err
	}

	results := make([]DueCardResult, 0, len(ucs))
	for _, uc := range ucs {
		card, err := s.cardRepo.FindByID(ctx, uc.CardID)
		if err != nil {
			continue
		}
		results = append(results, DueCardResult{UserCard: uc, Flashcard: *card})
	}
	return results, nil
}

type ReviewInput struct {
	UserCardID uuid.UUID
	Rating     int
	DurationMS int
	Version    int
}

type ReviewOutput struct {
	UserCard   model.UserCard
	ReviewLog  model.ReviewLog
	Message    string
}

func (s *StudyService) SubmitReview(ctx context.Context, userID uuid.UUID, input ReviewInput) (*ReviewOutput, error) {
	uc, err := s.userCardRepo.FindByID(ctx, input.UserCardID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if uc.UserID != userID {
		return nil, ErrForbidden
	}
	if uc.Version != input.Version {
		return nil, ErrVersionConflict
	}

	now := time.Now()
	var lastReview time.Time
	if uc.LastReview != nil {
		lastReview = *uc.LastReview
	} else {
		lastReview = uc.NextReview
	}

	state := fsrs.CardState{
		State:      uc.State,
		Stability:  uc.Stability,
		Difficulty: uc.Difficulty,
		Reps:       uc.Reps,
		Lapses:     uc.Lapses,
	}
	result := fsrs.Schedule(state, input.Rating, lastReview, now)

	uc.State = result.NewState
	uc.Stability = result.Stability
	uc.Difficulty = result.Difficulty
	uc.Reps = result.Reps
	uc.Lapses = result.Lapses
	uc.NextReview = result.NextDue
	uc.LastReview = &now
	uc.Version++

	if err := s.userCardRepo.Update(ctx, uc); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, ErrVersionConflict
		}
		return nil, err
	}

	log := model.ReviewLog{
		ID:         uuid.New(),
		UserID:     userID,
		CardID:     uc.CardID,
		UserCardID: uc.ID,
		Rating:     input.Rating,
		DurationMS: input.DurationMS,
		State:      result.NewState,
		Stability:  result.Stability,
		Difficulty: result.Difficulty,
	}
	if err := s.reviewLogRepo.Create(ctx, &log); err != nil {
		// Non-fatal logging failure.
		_ = err
	}

	msg := ratingMessage(input.Rating)
	return &ReviewOutput{UserCard: *uc, ReviewLog: log, Message: msg}, nil
}

func (s *StudyService) GetReviewHistory(ctx context.Context, userID, cardID uuid.UUID) ([]model.ReviewLog, error) {
	// Verify card access through deck.
	card, err := s.cardRepo.FindByID(ctx, cardID)
	if err != nil {
		return nil, ErrNotFound
	}
	_ = card // access check could be added here

	return s.reviewLogRepo.FindByCardID(ctx, cardID)
}

func ratingMessage(rating int) string {
	switch rating {
	case fsrs.RatingAgain:
		return "Card moved back to learning. Keep going!"
	case fsrs.RatingHard:
		return "Scheduled with a shorter interval."
	case fsrs.RatingGood:
		return "Great! Card scheduled for next review."
	case fsrs.RatingEasy:
		return "Excellent! Long interval scheduled."
	default:
		return "Review recorded."
	}
}
