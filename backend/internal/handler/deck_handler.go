package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/middleware"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/service"
)

type DeckHandler struct {
	deckSvc *service.DeckService
}

func NewDeckHandler(deckSvc *service.DeckService) *DeckHandler {
	return &DeckHandler{deckSvc: deckSvc}
}

type deckResponse struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	Title          string     `json:"title"`
	Description    *string    `json:"description"`
	Status         string     `json:"status"`
	Version        int        `json:"version"`
	CreatedAt      string     `json:"created_at"`
	UpdatedAt      string     `json:"updated_at"`
	FlashcardsCount int64     `json:"flashcards_count"`
}

func toDeckResponse(deck *model.Deck, count int64) deckResponse {
	return deckResponse{
		ID:              deck.ID,
		UserID:          deck.UserID,
		Title:           deck.Title,
		Description:     deck.Description,
		Status:          deck.Status,
		Version:         deck.Version,
		CreatedAt:       deck.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:       deck.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		FlashcardsCount: count,
	}
}

type createDeckRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
}

func (h *DeckHandler) Create(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	var req createDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.deckSvc.Create(c.Request.Context(), userID, service.CreateDeckInput{
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	count, _ := h.deckSvc.CardCount(c.Request.Context(), deck.ID)
	c.JSON(http.StatusCreated, toDeckResponse(deck, count))
}

func (h *DeckHandler) List(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	decks, err := h.deckSvc.List(c.Request.Context(), userID, skip, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]deckResponse, 0, len(decks))
	for _, d := range decks {
		count, _ := h.deckSvc.CardCount(c.Request.Context(), d.ID)
		responses = append(responses, toDeckResponse(&d, count))
	}
	c.JSON(http.StatusOK, responses)
}

func (h *DeckHandler) Get(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	deckID, err := uuid.Parse(c.Param("deck_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	deck, err := h.deckSvc.Get(c.Request.Context(), userID, deckID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "deck not found"})
			return
		}
		if errors.Is(err, service.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	count, _ := h.deckSvc.CardCount(c.Request.Context(), deck.ID)
	c.JSON(http.StatusOK, toDeckResponse(deck, count))
}

type updateDeckRequest struct {
	Version     int     `json:"version" binding:"required"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

func (h *DeckHandler) Update(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	deckID, err := uuid.Parse(c.Param("deck_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	var req updateDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.deckSvc.Update(c.Request.Context(), userID, deckID, service.UpdateDeckInput{
		Version:     req.Version,
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "deck not found"})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		case errors.Is(err, service.ErrVersionConflict):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	count, _ := h.deckSvc.CardCount(c.Request.Context(), deck.ID)
	c.JSON(http.StatusOK, toDeckResponse(deck, count))
}

func (h *DeckHandler) Delete(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	deckID, err := uuid.Parse(c.Param("deck_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	if err := h.deckSvc.Delete(c.Request.Context(), userID, deckID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "deck not found"})
			return
		}
		if errors.Is(err, service.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
