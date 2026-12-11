package database

import (
	"context"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Collection names, in one place.
const (
	ColUsers        = "users"
	ColMessages     = "messages"
	ColLocations    = "locations"
	ColDeviceStatus = "device_status"
)

// EnsureIndexes creates every index the app relies on. CreateMany is
// idempotent: an identical existing index is a no-op. A conflicting one
// (e.g. TTL changed) is logged, not fatal; drop it in Atlas to apply the new value.
func (m *Mongo) EnsureIndexes(ctx context.Context, locationTTLDays int, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	ttl := int32(locationTTLDays * 24 * 3600)
	specs := map[string][]mongo.IndexModel{
		ColUsers: {
			{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true).SetName("uniq_email")},
			{Keys: bson.D{{Key: "username", Value: 1}}, Options: options.Index().SetUnique(true).SetName("uniq_username")},
		},
		ColMessages: {
			// History query: WHERE roomId = ? ORDER BY timestamp DESC
			{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "timestamp", Value: -1}}, Options: options.Index().SetName("room_time")},
		},
		ColLocations: {
			{Keys: bson.D{{Key: "location", Value: "2dsphere"}}, Options: options.Index().SetName("geo")},
			{Keys: bson.D{{Key: "deviceId", Value: 1}, {Key: "timestamp", Value: -1}}, Options: options.Index().SetName("device_time")},
			// TTL: MongoDB deletes documents once timestamp is older than `ttl` seconds.
			{Keys: bson.D{{Key: "timestamp", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(ttl).SetName("ttl_timestamp")},
		},
		ColDeviceStatus: {
			{Keys: bson.D{{Key: "deviceId", Value: 1}}, Options: options.Index().SetUnique(true).SetName("uniq_device")},
			{Keys: bson.D{{Key: "location", Value: "2dsphere"}}, Options: options.Index().SetName("geo")},
			{Keys: bson.D{{Key: "timestamp", Value: -1}}, Options: options.Index().SetName("recent")},
		},
	}

	for col, models := range specs {
		if _, err := m.DB.Collection(col).Indexes().CreateMany(ctx, models); err != nil {
			log.Warn("index creation failed", "collection", col, "error", err)
		}
	}
	log.Info("mongodb indexes ensured", "locationTTLDays", locationTTLDays)
}
