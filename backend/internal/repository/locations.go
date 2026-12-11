package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/location-telemetry/backend/internal/database"
	"github.com/location-telemetry/backend/internal/models"
)

// Locations writes GPS fixes to `locations` (history) and `device_status` (latest per device).
type Locations struct {
	history *mongo.Collection
	status  *mongo.Collection
}

// NewLocations builds the repository.
func NewLocations(m *database.Mongo) *Locations {
	return &Locations{
		history: m.DB.Collection(database.ColLocations),
		status:  m.DB.Collection(database.ColDeviceStatus),
	}
}

// Insert appends the fix to history and upserts the device's latest status.
// Two writes instead of a transaction: the status doc is a cache that the
// next fix overwrites anyway, so eventual consistency is fine here.
func (r *Locations) Insert(ctx context.Context, loc *models.Location) error {
	res, err := r.history.InsertOne(ctx, loc)
	if err != nil {
		return err
	}
	loc.ID = res.InsertedID.(primitive.ObjectID)

	latest := *loc
	latest.ID = primitive.NilObjectID // let the status doc keep its own _id
	_, err = r.status.UpdateOne(ctx,
		// Only move forward in time: an old, delayed background ping must not overwrite a newer fix.
		bson.M{"deviceId": loc.DeviceID, "timestamp": bson.M{"$lt": loc.Timestamp}},
		bson.M{"$set": latest},
		options.Update().SetUpsert(true),
	)
	if mongo.IsDuplicateKeyError(err) {
		return nil // a newer fix already exists for this device; history is still saved
	}
	return err
}

// Latest returns the most recent fix of every device seen since `since`.
func (r *Locations) Latest(ctx context.Context, since time.Time) ([]models.Location, error) {
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(500)
	return r.find(ctx, r.status, bson.M{"timestamp": bson.M{"$gte": since}}, opts)
}

// Nearby returns latest device positions within radiusMeters of a point,
// nearest first. Requires the 2dsphere index on device_status.location.
func (r *Locations) Nearby(ctx context.Context, lat, lng, radiusMeters float64, limit int64) ([]models.Location, error) {
	filter := bson.M{"location": bson.M{"$nearSphere": bson.M{
		"$geometry":    models.NewPoint(lat, lng),
		"$maxDistance": radiusMeters,
	}}}
	return r.find(ctx, r.status, filter, options.Find().SetLimit(limit))
}

// History returns one device's track since `since`, oldest first.
func (r *Locations) History(ctx context.Context, deviceID string, since time.Time, limit int64) ([]models.Location, error) {
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: 1}}).SetLimit(limit)
	return r.find(ctx, r.history, bson.M{"deviceId": deviceID, "timestamp": bson.M{"$gte": since}}, opts)
}

func (r *Locations) find(ctx context.Context, col *mongo.Collection, filter bson.M, opts *options.FindOptions) ([]models.Location, error) {
	cur, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	out := []models.Location{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}
