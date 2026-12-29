package repositories

import (
	"context"
	"time"

	"family-restaurant-golang/internal/modules/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type RefreshTokenRepository struct {
	Collection *mongo.Collection
}

func NewRefreshTokenRepository(db *mongo.Database) *RefreshTokenRepository {
	return &RefreshTokenRepository{Collection: db.Collection("refresh_tokens")}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	_, err := r.Collection.InsertOne(ctx, token)
	return err
}

func (r *RefreshTokenRepository) FindByHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	err := r.Collection.FindOne(ctx, bson.M{"token_hash": hash}).Decode(&token)
	if err != nil {
		return nil, err
	}
	return &token, nil
}

// Chỉ một request có thể thu hồi thành công token cũ.
func (r *RefreshTokenRepository) Revoke(ctx context.Context, hash string, now time.Time) (bool, error) {
	result, err := r.Collection.UpdateOne(
		ctx,
		bson.M{
			"token_hash":          hash,
			"revoked_at":          bson.M{"$exists": false},
			"expires_at":          bson.M{"$gt": now},
			"absolute_expires_at": bson.M{"$gt": now},
		},
		bson.M{
			"$set": bson.M{"revoked_at": now},
		},
	)
	if err != nil {
		return false, err
	}
	return result.ModifiedCount == 1, nil
}

func (r *RefreshTokenRepository) RevokeFamily(ctx context.Context, familyID interface{}, now time.Time) error {
	_, err := r.Collection.UpdateMany(
		ctx,
		bson.M{
			"family_id":  familyID,
			"revoked_at": bson.M{"$exists": false},
		},
		bson.M{
			"$set": bson.M{"revoked_at": now},
		},
	)
	return err
}
