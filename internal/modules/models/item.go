package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type ItemStatus string

const (
	ItemAvailable   ItemStatus = "available"
	ItemUnavailable ItemStatus = "unavailable"
	ItemHidden      ItemStatus = "hidden"
)

type Item struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Index       int                `bson:"index" json:"index"`
	Name        string             `bson:"name" json:"name"`
	Category    primitive.ObjectID `bson:"category" json:"category"`
	Status      ItemStatus         `bson:"status" json:"status"`
	Price       int                `bson:"price" json:"price"`
	Picture     string             `bson:"picture" json:"picture"`
	Description string             `bson:"description" json:"description"`
}

func (s ItemStatus) IsValid() bool {
	switch s {
	case ItemAvailable, ItemUnavailable, ItemHidden:
		return true
	default:
		return false
	}
}
