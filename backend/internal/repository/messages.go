package repository

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/location-telemetry/backend/internal/database"
	"github.com/location-telemetry/backend/internal/models"
)

// Messages stores chat messages in the `messages` collection.
type Messages struct{ col *mongo.Collection }

// NewMessages builds the repository.
func NewMessages(m *database.Mongo) *Messages {
	return &Messages{col: m.DB.Collection(database.ColMessages)}
}

// Insert saves a message and fills in its ID.
func (r *Messages) Insert(ctx context.Context, msg *models.Message) error {
	res, err := r.col.InsertOne(ctx, msg)
	if err != nil {
		return err
	}
	msg.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

// ListByRoom returns up to `limit` messages older than `before`, oldest first.
// Uses the {roomId:1, timestamp:-1} index; "before" gives cursor-based paging.
func (r *Messages) ListByRoom(ctx context.Context, roomID string, before time.Time, limit int64) ([]models.Message, error) {
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(limit)
	cur, err := r.col.Find(ctx, bson.M{"roomId": roomID, "timestamp": bson.M{"$lt": before}}, opts)
	if err != nil {
		return nil, err
	}
	out := []models.Message{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	slices.Reverse(out) // newest-first from the index → oldest-first for the UI
	return out, nil
}

// Rooms returns every roomId that has at least one message.
func (r *Messages) Rooms(ctx context.Context) ([]string, error) {
	values, err := r.col.Distinct(ctx, "roomId", bson.M{})
	if err != nil {
		return nil, err
	}
	rooms := make([]string, 0, len(values))
	for _, v := range values {
		if s, ok := v.(string); ok {
			rooms = append(rooms, s)
		}
	}
	return rooms, nil
}
