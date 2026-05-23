package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sigmacards/backend/internal/middleware"
	"github.com/sigmacards/backend/internal/model"
	"github.com/sigmacards/backend/internal/service"
)

type GenerationHandler struct {
	genSvc  *service.GenerationService
	cardSvc *service.CardService
}

func NewGenerationHandler(genSvc *service.GenerationService, cardSvc *service.CardService) *GenerationHandler {
	return &GenerationHandler{genSvc: genSvc, cardSvc: cardSvc}
}

type generationSummaryResponse struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	DeckID         *uuid.UUID `json:"deck_id"`
	RequestedCount int        `json:"requested_count"`
	GeneratedCount int        `json:"generated_count"`
	IsStopped      bool       `json:"is_stopped"`
	CreatedAt      string     `json:"created_at"`
	CompletedAt    *string    `json:"completed_at"`
}

func toGenerationSummary(gen model.Generation) generationSummaryResponse {
	r := generationSummaryResponse{
		ID:             gen.ID,
		UserID:         gen.UserID,
		DeckID:         gen.DeckID,
		RequestedCount: gen.RequestedCount,
		GeneratedCount: gen.GeneratedCount,
		IsStopped:      gen.IsStopped,
		CreatedAt:      gen.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if gen.CompletedAt != nil {
		t := gen.CompletedAt.UTC().Format("2006-01-02T15:04:05Z")
		r.CompletedAt = &t
	}
	return r
}

type generationCardEntry struct {
	ID        uuid.UUID       `json:"id"`
	Position  int             `json:"position"`
	Content   json.RawMessage `json:"content"`
	CreatedAt string          `json:"created_at"`
}

type generationDetailsResponse struct {
	generationSummaryResponse
	Cards []generationCardEntry `json:"cards"`
}

// ─── Start generation ─────────────────────────────────────────────────────────

type startTextRequest struct {
	Text   string `json:"text" binding:"required"`
	Count  int    `json:"count" binding:"required,min=1,max=50"`
	DeckID string `json:"deck_id"`
}

// StartText accepts plain text and enqueues an async Kafka generation job.
// POST /api/v1/generations
func (h *GenerationHandler) StartText(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	var req startTextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var deckID *uuid.UUID
	if req.DeckID != "" {
		id, err := uuid.Parse(req.DeckID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
			return
		}
		deckID = &id
	}

	gen, err := h.genSvc.StartTextGeneration(c.Request.Context(), service.StartGenerationInput{
		UserID:         userID,
		DeckID:         deckID,
		Text:           req.Text,
		CardsCount:     req.Count,
		GenerationMode: "generate",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, toGenerationSummary(*gen))
}

// StartPDF accepts a multipart PDF upload and enqueues an async Kafka extract job.
// POST /api/v1/generations/pdf
func (h *GenerationHandler) StartPDF(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file field"})
		return
	}
	defer file.Close()

	pdfBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	count, _ := strconv.Atoi(c.Request.FormValue("target_count"))
	if count < 1 {
		count = 10
	}

	var deckID *uuid.UUID
	if deckIDStr := c.Request.FormValue("deck_id"); deckIDStr != "" {
		id, err := uuid.Parse(deckIDStr)
		if err == nil {
			deckID = &id
		}
	}

	gen, err := h.genSvc.StartPDFGeneration(c.Request.Context(), service.StartPDFGenerationInput{
		UserID:     userID,
		DeckID:     deckID,
		PDFBytes:   pdfBytes,
		CardsCount: count,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, toGenerationSummary(*gen))
}

// ─── List / Get ───────────────────────────────────────────────────────────────

func (h *GenerationHandler) List(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	gens, err := h.genSvc.List(c.Request.Context(), userID, skip, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]generationSummaryResponse, 0, len(gens))
	for _, g := range gens {
		responses = append(responses, toGenerationSummary(g))
	}
	c.JSON(http.StatusOK, responses)
}

func (h *GenerationHandler) Get(c *gin.Context) {
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	genID, err := uuid.Parse(c.Param("generation_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid generation_id"})
		return
	}

	gen, err := h.genSvc.Get(c.Request.Context(), userID, genID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "generation not found"})
			return
		}
		if errors.Is(err, service.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Load associated cards.
	genCards, err := h.genSvc.GetCards(c.Request.Context(), genID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	cardEntries := make([]generationCardEntry, 0, len(genCards))
	for _, gc := range genCards {
		card, err := h.cardSvc.Get(c.Request.Context(), userID, gc.CardID)
		if err != nil {
			continue
		}
		cardEntries = append(cardEntries, generationCardEntry{
			ID:        card.ID,
			Position:  gc.Position,
			Content:   card.Content,
			CreatedAt: gc.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}

	c.JSON(http.StatusOK, generationDetailsResponse{
		generationSummaryResponse: toGenerationSummary(*gen),
		Cards:                     cardEntries,
	})
}
