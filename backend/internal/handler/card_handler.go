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

type CardHandler struct {
	cardSvc *service.CardService
}

func NewCardHandler(cardSvc *service.CardService) *CardHandler {
	return &CardHandler{cardSvc: cardSvc}
}

type flashcardResponse struct {
	ID          uuid.UUID       `json:"id"`
	DeckID      uuid.UUID       `json:"deck_id"`
	SourceID    *uuid.UUID      `json:"source_id"`
	Content     json.RawMessage `json:"content"`
	Position    int             `json:"position"`
	IsSuspended bool            `json:"is_suspended"`
	Version     int             `json:"version"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

func toFlashcardResponse(card *model.Flashcard) flashcardResponse {
	return flashcardResponse{
		ID:          card.ID,
		DeckID:      card.DeckID,
		SourceID:    card.SourceID,
		Content:     card.Content,
		Position:    card.Position,
		IsSuspended: card.IsSuspended,
		Version:     card.Version,
		CreatedAt:   card.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   card.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

type blockRequest struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Content string          `json:"content,omitempty"`
	Meta    json.RawMessage `json:"meta,omitempty"`
}

type cardContentRequest struct {
	Front []blockRequest `json:"front"`
	Back  []blockRequest `json:"back"`
}

type createCardRequest struct {
	Content  cardContentRequest `json:"content" binding:"required"`
	Position *int               `json:"position"`
	SourceID *string            `json:"source_id"`
}

func (h *CardHandler) Create(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	deckID, err := uuid.Parse(c.Param("deck_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	var req createCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	content := requestToContent(req.Content)
	input := service.CreateCardInput{
		DeckID:   deckID,
		Content:  content,
		Position: req.Position,
	}
	if req.SourceID != nil {
		sid, err := uuid.Parse(*req.SourceID)
		if err == nil {
			input.SourceID = &sid
		}
	}

	card, err := h.cardSvc.Create(c.Request.Context(), userID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "deck not found"})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusCreated, toFlashcardResponse(card))
}

func (h *CardHandler) List(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	deckID, err := uuid.Parse(c.Param("deck_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	cards, err := h.cardSvc.List(c.Request.Context(), userID, deckID, skip, limit)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "deck not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]flashcardResponse, 0, len(cards))
	for _, card := range cards {
		responses = append(responses, toFlashcardResponse(&card))
	}
	c.JSON(http.StatusOK, responses)
}

func (h *CardHandler) Get(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	cardID, err := uuid.Parse(c.Param("card_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}

	card, err := h.cardSvc.Get(c.Request.Context(), userID, cardID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "card not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toFlashcardResponse(card))
}

type updateCardRequest struct {
	Version     int                 `json:"version" binding:"required"`
	Content     *cardContentRequest `json:"content"`
	Position    *int                `json:"position"`
	IsSuspended *bool               `json:"is_suspended"`
}

func (h *CardHandler) Update(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	cardID, err := uuid.Parse(c.Param("card_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}

	var req updateCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	input := service.UpdateCardInput{
		Version:     req.Version,
		Position:    req.Position,
		IsSuspended: req.IsSuspended,
	}
	if req.Content != nil {
		content := requestToContent(*req.Content)
		input.Content = &content
	}

	card, err := h.cardSvc.Update(c.Request.Context(), userID, cardID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "card not found"})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		case errors.Is(err, service.ErrVersionConflict):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, toFlashcardResponse(card))
}

func (h *CardHandler) Delete(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	cardID, err := uuid.Parse(c.Param("card_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}

	if err := h.cardSvc.Delete(c.Request.Context(), userID, cardID); err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "card not found"})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.Status(http.StatusNoContent)
}

func requestToContent(req cardContentRequest) model.CardContent {
	front := make([]model.Block, 0, len(req.Front))
	for _, b := range req.Front {
		front = append(front, model.Block{ID: b.ID, Type: b.Type, Content: b.Content, Meta: b.Meta})
	}
	back := make([]model.Block, 0, len(req.Back))
	for _, b := range req.Back {
		back = append(back, model.Block{ID: b.ID, Type: b.Type, Content: b.Content, Meta: b.Meta})
	}
	return model.CardContent{Front: front, Back: back}
}
