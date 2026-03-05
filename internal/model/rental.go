package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Rental struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	UserID   primitive.ObjectID `bson:"user_id"`
	BookID   primitive.ObjectID `bson:"book_id"`
	Returned bool               `bson:"returned"`
}
