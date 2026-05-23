package handler

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/sigmacards/backend/internal/middleware"
	jwtpkg "github.com/sigmacards/backend/pkg/jwt"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Handlers struct {
	Auth       *AuthHandler
	User       *UserHandler
	Deck       *DeckHandler
	Card       *CardHandler
	Review     *ReviewHandler
	Generation *GenerationHandler
	Image      *ImageHandler
}

func SetupRouter(
	h *Handlers,
	jwtMgr *jwtpkg.Manager,
	rdb *redis.Client,
	logger *zap.Logger,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// Health + root
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "SigmaCards API", "version": "1.0.0"})
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Swagger docs
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")

	// Auth routes (no auth required)
	auth := api.Group("/auth")
	{
		auth.POST("/register", h.Auth.Register)
		auth.POST("/login", h.Auth.Login)
		auth.POST("/refresh", h.Auth.Refresh)
	}

	// Authenticated routes
	authed := api.Group("")
	authed.Use(middleware.Auth(jwtMgr))
	authed.Use(middleware.Idempotency(rdb, logger))

	// Users
	authed.GET("/users/me", h.User.Me)

	// Decks and nested cards
	decks := authed.Group("/decks")
	{
		decks.POST("/", h.Deck.Create)
		decks.GET("/", h.Deck.List)
		decks.GET("/:deck_id", h.Deck.Get)
		decks.PATCH("/:deck_id", h.Deck.Update)
		decks.DELETE("/:deck_id", h.Deck.Delete)

		decks.POST("/:deck_id/cards", h.Card.Create)
		decks.GET("/:deck_id/cards", h.Card.List)
		decks.GET("/:deck_id/cards/:card_id", h.Card.Get)
		decks.PATCH("/:deck_id/cards/:card_id", h.Card.Update)
		decks.DELETE("/:deck_id/cards/:card_id", h.Card.Delete)
	}

	// Study
	study := authed.Group("/study")
	{
		study.GET("/queue", h.Review.GetDue)
		study.POST("/reviews", h.Review.Submit)
		study.GET("/history/:card_id", h.Review.History)
	}

	// Images
	authed.POST("/images/", h.Image.InitiateUpload)

	// Generations
	generations := authed.Group("/generations")
	{
		generations.POST("", h.Generation.StartText)
		generations.POST("/pdf", h.Generation.StartPDF)
		generations.GET("", h.Generation.List)
		generations.GET("/:generation_id", h.Generation.Get)
	}

	return r
}
