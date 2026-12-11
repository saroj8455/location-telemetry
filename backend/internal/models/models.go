// Package models defines the domain types stored in MongoDB and sent as JSON.
//
// The same struct carries both `bson` tags (MongoDB field names) and `json`
// tags (API field names). Fields tagged json:"-" are never sent to clients.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User is a registered account (collection: users).
type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username     string             `bson:"username" json:"username"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"passwordHash" json:"-"` // bcrypt hash, never exposed
	CreatedAt    time.Time          `bson:"createdAt" json:"createdAt"`
}

// Message is one chat message (collection: messages).
type Message struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RoomID     string             `bson:"roomId" json:"roomId"`
	SenderID   string             `bson:"senderId" json:"senderId"`
	SenderName string             `bson:"senderName" json:"senderName"` // denormalised: no join needed to render
	Content    string             `bson:"content" json:"content"`
	Timestamp  time.Time          `bson:"timestamp" json:"timestamp"`
}

// GeoPoint is a GeoJSON Point. MongoDB's 2dsphere index requires this shape.
// NOTE the order: coordinates are [longitude, latitude].
type GeoPoint struct {
	Type        string    `bson:"type" json:"type"`
	Coordinates []float64 `bson:"coordinates" json:"coordinates"`
}

// NewPoint builds a GeoJSON point from latitude/longitude.
func NewPoint(lat, lng float64) GeoPoint {
	return GeoPoint{Type: "Point", Coordinates: []float64{lng, lat}}
}

// Location is one GPS fix.
// Stored in two collections:
//   - locations:     every fix (history, expires via TTL index)
//   - device_status: one document per device, upserted with the latest fix
type Location struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	DeviceID  string             `bson:"deviceId" json:"deviceId"`
	UserID    string             `bson:"userId" json:"userId"`
	Username  string             `bson:"username" json:"username"`
	Latitude  float64            `bson:"latitude" json:"latitude"`
	Longitude float64            `bson:"longitude" json:"longitude"`
	Accuracy  float64            `bson:"accuracy" json:"accuracy"`                   // metres
	Speed     *float64           `bson:"speed,omitempty" json:"speed,omitempty"`     // m/s
	Heading   *float64           `bson:"heading,omitempty" json:"heading,omitempty"` // degrees
	Point     GeoPoint           `bson:"location" json:"-"`                          // GeoJSON for the 2dsphere index
	Source    string             `bson:"source" json:"source"`                       // "ws" | "http"
	Timestamp time.Time          `bson:"timestamp" json:"timestamp"`
}

// LocationInput is what a client sends (WebSocket LOCATION_UPDATE payload or POST /api/location/ping).
type LocationInput struct {
	DeviceID  string     `json:"deviceId"`
	Latitude  float64    `json:"latitude"`
	Longitude float64    `json:"longitude"`
	Accuracy  float64    `json:"accuracy"`
	Speed     *float64   `json:"speed,omitempty"`
	Heading   *float64   `json:"heading,omitempty"`
	Timestamp *time.Time `json:"timestamp,omitempty"` // device time; server time if omitted
}
