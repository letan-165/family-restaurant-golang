
package repositories

import (
	"context"

	"family-restaurant-golang/internal/modules/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ItemRepository struct {
	Collection *mongo.Collection
}

func NewItemRepository(db *mongo.Database) *ItemRepository {
	return &ItemRepository{	Collection: db.Collection("items"),}
}

// CREATE
func (r *ItemRepository) Create(ctx context.Context, item *models.Item) error {
	_, err := r.Collection.InsertOne(ctx, item)
	return err
}

// GET ALL
func (r *ItemRepository) GetAll(ctx context.Context) ([]models.Item, error) {
	var items []models.Item

	cursor, err := r.Collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}

	return items, nil
}

// GET BY ID
func (r *ItemRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Item, error) {
	var item models.Item

	err := r.Collection.FindOne(ctx, bson.M{"_id": id}).Decode(&item)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// UPDATE
func (r *ItemRepository) Update(ctx context.Context, id primitive.ObjectID, item *models.Item) error {
	update := bson.M{
		"$set": bson.M{
			"index":       item.Index,
			"name":        item.Name,
			"category":    item.Category,
			"status":      item.Status,
			"price":       item.Price,
			"picture":     item.Picture,
			"description": item.Description,
		},
	}

	_, err := r.Collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// DELETE
func (r *ItemRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.Collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
