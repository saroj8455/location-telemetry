// Package database wraps the official MongoDB Go driver.
//
// One *mongo.Client is created at startup and shared by every request:
// the client is goroutine-safe and maintains its own connection pool.
package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Mongo bundles the client and the selected database.
type Mongo struct {
	Client *mongo.Client
	DB     *mongo.Database
}

// Connect opens a pooled connection to MongoDB (Atlas) and verifies it with a ping.
func Connect(ctx context.Context, uri, dbName string) (*Mongo, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// ServerAPI pins the Stable API version so Atlas upgrades don't break us.
	opts := options.Client().
		ApplyURI(uri).
		SetServerAPIOptions(options.ServerAPI(options.ServerAPIVersion1)).
		SetAppName("location-telemetry-backend").
		SetMaxPoolSize(50)

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongo ping: %w", err)
	}
	return &Mongo{Client: client, DB: client.Database(dbName)}, nil
}

// Ping checks the connection and returns the round-trip latency.
func (m *Mongo) Ping(ctx context.Context) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	start := time.Now()
	err := m.Client.Ping(ctx, readpref.Primary())
	return time.Since(start), err
}

// Close disconnects the client (called on graceful shutdown).
func (m *Mongo) Close(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
