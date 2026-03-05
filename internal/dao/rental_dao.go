package dao

import (
	"context"
	"lms/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RentalDAO interface {
	CreateRental(userID, bookID string) error
	GetRentals() ([]model.Rental, error)
	ReturnBook(rentalID string) error
}

type rentalDAO struct {
	db *mongo.Database
}

func NewRentalDAO(db *mongo.Database) RentalDAO {
	return &rentalDAO{
		db: db,
	}
}

func (d *rentalDAO) CreateRental(userID, bookID string) error {
	collection := d.db.Collection("rentals")

	userOID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}
	bookOID, err := primitive.ObjectIDFromHex(bookID)
	if err != nil {
		return err
	}

	rental := &model.Rental{
		ID:       primitive.NewObjectID(),
		UserID:   userOID,
		BookID:   bookOID,
		Returned: false,
	}

	_, err = collection.InsertOne(context.Background(), rental)
	return err
}

func (d *rentalDAO) GetRentals() ([]model.Rental, error) {
	collection := d.db.Collection("rentals")
	cursor, err := collection.Find(context.Background(), bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var rentals []model.Rental
	if err := cursor.All(context.Background(), &rentals); err != nil {
		return nil, err
	}
	return rentals, nil
}

func (d *rentalDAO) ReturnBook(rentalID string) error {
	collection := d.db.Collection("rentals")
	objectID, err := primitive.ObjectIDFromHex(rentalID)
	if err != nil {
		return err
	}
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": bson.M{"returned": true}}
	_, err = collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		return err
	}
	return nil
}
