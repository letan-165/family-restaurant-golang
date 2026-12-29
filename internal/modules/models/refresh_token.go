package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RefreshToken struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID            primitive.ObjectID `bson:"user_id" json:"user_id"`
	FamilyID          primitive.ObjectID `bson:"family_id" json:"family_id"`
	TokenHash         string             `bson:"token_hash" json:"-"`
	ExpiresAt         time.Time          `bson:"expires_at" json:"expires_at"`
	AbsoluteExpiresAt time.Time          `bson:"absolute_expires_at" json:"absolute_expires_at"`
	CreatedAt         time.Time          `bson:"created_at" json:"created_at"`
	RevokedAt         *time.Time         `bson:"revoked_at,omitempty" json:"revoked_at,omitempty"`
}
