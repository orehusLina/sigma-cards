package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/middleware"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/service"
)

type ReviewHandler struct {
	studySvc *service.StudyService
}

func NewReviewHandler(studySvc *service.StudyService) *ReviewHandler {
	return &ReviewHandler{studySvc: studySvc}
}

type dueCardResponse struct {
	UserCardID uuid.UUID       `json:"user_card_id"`
	CardID     uuid.UUID       `json:"card_id"`
	Content    json.RawMessage `json:"content"`
	State      int             `json:"state"`
	Stability  float64         `json:"stability"`
	Difficulty float64         `json:"difficulty"`
	Version    int             `json:"version"`
}

func toDueCardResponse(r service.DueCardResult) dueCardResponse {
	return dueCardResponse{
		UserCardID: r.UserCard.ID,
		CardID:     r.Flashcard.ID,
		Content:    r.Flashcard.Content,
		State:      r.UserCard.State,
		Stability:  r.UserCard.Stability,
		Difficulty: r.UserCard.Difficulty,
		Version:    r.UserCard.Version,
	}
}

func (h *ReviewHandler) GetDue(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	var deckID *uuid.UUID
	if deckIDStr := c.Query("deck_id"); deckIDStr != "" {
		id, err := uuid.Parse(deckIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
			return
		}
		deckID = &id
	}

	cards, err := h.studySvc.GetDueCards(c.Request.Context(), userID, deckID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]dueCardResponse, 0, len(cards))
	for _, r := range cards {
		responses = append(responses, toDueCardResponse(r))
	}
	c.JSON(http.StatusOK, responses)
}

type submitReviewRequest struct {
	UserCardID string `json:"user_card_id" binding:"required"`
	Rating     int    `json:"rating" binding:"required,min=1,max=4"`
	DurationMS int    `json:"duration_ms"`
	Version    int    `json:"version" binding:"required"`
}

type reviewResponse struct {
	UserCardID uuid.UUID `json:"user_card_id"`
	NewState   int       `json:"new_state"`
	NextDue    string    `json:"next_due"`
	Stability  float64   `json:"stability"`
	Difficulty float64   `json:"difficulty"`
	Version    int       `json:"version"`
	Message    string    `json:"message"`
}

func (h *ReviewHandler) Submit(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	var req submitReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	userCardID, err := uuid.Parse(req.UserCardID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_card_id"})
		return
	}

	result, err := h.studySvc.SubmitReview(c.Request.Context(), userID, service.ReviewInput{
		UserCardID: userCardID,
		Rating:     req.Rating,
		DurationMS: req.DurationMS,
		Version:    req.Version,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user_card not found"})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		case errors.Is(err, service.ErrVersionConflict):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, reviewResponse{
		UserCardID: result.UserCard.ID,
		NewState:   result.UserCard.State,
		NextDue:    result.UserCard.NextReview.UTC().Format("2006-01-02T15:04:05Z"),
		Stability:  result.UserCard.Stability,
		Difficulty: result.UserCard.Difficulty,
		Version:    result.UserCard.Version,
		Message:    result.Message,
	})
}

type reviewLogEntry struct {
	ID         uuid.UUID `json:"id"`
	UserID     uuid.UUID `json:"user_id"`
	CardID     uuid.UUID `json:"card_id"`
	UserCardID uuid.UUID `json:"user_card_id"`
	Rating     int       `json:"rating"`
	DurationMS int       `json:"duration_ms"`
	State      int       `json:"state"`
	Stability  float64   `json:"stability"`
	Difficulty float64   `json:"difficulty"`
	CreatedAt  string    `json:"created_at"`
}

func toReviewLogEntry(log model.ReviewLog) reviewLogEntry {
	return reviewLogEntry{
		ID:         log.ID,
		UserID:     log.UserID,
		CardID:     log.CardID,
		UserCardID: log.UserCardID,
		Rating:     log.Rating,
		DurationMS: log.DurationMS,
		State:      log.State,
		Stability:  log.Stability,
		Difficulty: log.Difficulty,
		CreatedAt:  log.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

func (h *ReviewHandler) History(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	cardID, err := uuid.Parse(c.Param("card_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}

	logs, err := h.studySvc.GetReviewHistory(c.Request.Context(), userID, cardID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "card not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	entries := make([]reviewLogEntry, 0, len(logs))
	for _, log := range logs {
		entries = append(entries, toReviewLogEntry(log))
	}
	c.JSON(http.StatusOK, entries)
}
