package handlers

import (
	"context"
	"time"

	"github.com/location-telemetry/backend/internal/models"
)

// Interfaces are declared where they are CONSUMED (idiomatic Go). The
// repository package satisfies them implicitly; tests use in-memory fakes.

// UserStore persists accounts.
type UserStore interface {
	Create(ctx context.Context, u *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id string) (*models.User, error)
}

// MessageStore persists chat messages.
type MessageStore interface {
	Insert(ctx context.Context, m *models.Message) error
	ListByRoom(ctx context.Context, roomID string, before time.Time, limit int64) ([]models.Message, error)
	Rooms(ctx context.Context) ([]string, error)
}

// LocationStore persists GPS fixes.
type LocationStore interface {
	Insert(ctx context.Context, l *models.Location) error
	Latest(ctx context.Context, since time.Time) ([]models.Location, error)
	Nearby(ctx context.Context, lat, lng, radiusMeters float64, limit int64) ([]models.Location, error)
	History(ctx context.Context, deviceID string, since time.Time, limit int64) ([]models.Location, error)
}
