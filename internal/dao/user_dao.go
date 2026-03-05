package dao

import (
	"context"
	"errors"
	"lms/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserDAO interface {
	IsAdmin(userID string) (bool, error)
}

type userDAO struct {
	db *mongo.Database
}

func NewUserDAO(db *mongo.Database) UserDAO {
	return &userDAO{db: db}
}

func (d *userDAO) IsAdmin(userID string) (bool, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return false, errors.New("invalid user id")
	}

	var user model.User
	err = d.db.Collection("users").FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return false, errors.New("user not found")
	}

	return user.Role == "admin", nil
}
