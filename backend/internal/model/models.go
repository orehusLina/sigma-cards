package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ─── Users ────────────────────────────────────────────────────────────────────

type User struct {
	ID           uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Username     string     `gorm:"not null"`
	Email        string     `gorm:"not null;uniqueIndex"`
	PasswordHash string     `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time `gorm:"index"`
}

func (User) TableName() string { return "users" }

type RefreshSession struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	TokenHash string    `gorm:"not null;uniqueIndex"`
	UserAgent string
	IPAddress string
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
}

func (RefreshSession) TableName() string { return "refresh_sessions" }

// ─── Decks ────────────────────────────────────────────────────────────────────

type Deck struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null"`
	Title       string     `gorm:"not null"`
	Description *string
	Status      string     `gorm:"not null;default:'private'"`
	Version     int        `gorm:"not null;default:1"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index"`
}

func (Deck) TableName() string { return "decks" }

// ─── Flashcards ───────────────────────────────────────────────────────────────

// CardContent is the JSONB content of a flashcard.
type CardContent struct {
	Front []Block `json:"front"`
	Back  []Block `json:"back"`
}

// Block is a union of TextBlock | ImageBlock.
type Block struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"` // "text" or "image"
	Content string          `json:"content,omitempty"`
	Meta    json.RawMessage `json:"meta,omitempty"`
	// For image blocks returned to the client, the URL is resolved at read time.
	ImageURL string `json:"image_url,omitempty"`
}

type Flashcard struct {
	ID          uuid.UUID       `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DeckID      uuid.UUID       `gorm:"type:uuid;not null"`
	SourceID    *uuid.UUID      `gorm:"type:uuid"`
	Content     json.RawMessage `gorm:"type:jsonb;not null"`
	Position    int             `gorm:"not null;default:0"`
	IsSuspended bool            `gorm:"not null;default:false"`
	Version     int             `gorm:"not null;default:1"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time      `gorm:"index"`
}

func (Flashcard) TableName() string { return "flashcards" }

// ─── UserCards (FSRS state) ───────────────────────────────────────────────────

type UserCard struct {
	ID         uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID     uuid.UUID  `gorm:"type:uuid;not null"`
	CardID     uuid.UUID  `gorm:"type:uuid;not null"`
	State      int        `gorm:"not null;default:0"`
	Stability  float64    `gorm:"not null;default:0"`
	Difficulty float64    `gorm:"not null;default:0"`
	Reps       int        `gorm:"not null;default:0"`
	Lapses     int        `gorm:"not null;default:0"`
	NextReview time.Time  `gorm:"not null;default:now()"`
	LastReview *time.Time
	Version    int        `gorm:"not null;default:1"`
}

func (UserCard) TableName() string { return "user_cards" }

// ─── ReviewLogs ───────────────────────────────────────────────────────────────

type ReviewLog struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID     uuid.UUID `gorm:"type:uuid;not null"`
	CardID     uuid.UUID `gorm:"type:uuid;not null"`
	UserCardID uuid.UUID `gorm:"type:uuid;not null"`
	Rating     int       `gorm:"not null"`
	DurationMS int       `gorm:"not null;default:0"`
	State      int       `gorm:"not null"`
	Stability  float64   `gorm:"not null"`
	Difficulty float64   `gorm:"not null"`
	CreatedAt  time.Time
}

func (ReviewLog) TableName() string { return "review_logs" }

// ─── Generations ──────────────────────────────────────────────────────────────

type Generation struct {
	ID             uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null"`
	DeckID         *uuid.UUID `gorm:"type:uuid"`
	RequestedCount int        `gorm:"not null;default:0"`
	GeneratedCount int        `gorm:"not null;default:0"`
	IsStopped      bool       `gorm:"not null;default:false"`
	CreatedAt      time.Time
	CompletedAt    *time.Time
}

func (Generation) TableName() string { return "generations" }

type GenerationCard struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	GenerationID uuid.UUID `gorm:"type:uuid;not null"`
	CardID       uuid.UUID `gorm:"type:uuid;not null"`
	Position     int       `gorm:"not null;default:0"`
	CreatedAt    time.Time
}

func (GenerationCard) TableName() string { return "generation_cards" }

// ─── Images ───────────────────────────────────────────────────────────────────

type Image struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	ObjectName  string    `gorm:"not null"`
	ContentType string    `gorm:"not null"`
	CreatedAt   time.Time
}

func (Image) TableName() string { return "images" }
