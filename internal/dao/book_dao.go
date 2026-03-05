package dao

import (
	"context"
	"lms/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type BookDAO interface {
	CreateBook(book *model.Book) error
	GetBooks() ([]model.Book, error)
	UpdateBook(id string, book *model.Book) error
}

type bookDAO struct {
	db *mongo.Database
}

func NewBookDAO(db *mongo.Database) BookDAO {
	return &bookDAO{
		db: db,
	}
}

func (d *bookDAO) CreateBook(book *model.Book) error {
	collection := d.db.Collection("books")
	book.ID = primitive.NewObjectID()
	_, err := collection.InsertOne(context.Background(), book)
	return err
}

func (d *bookDAO) GetBooks() ([]model.Book, error) {
	collection := d.db.Collection("books")
	cursor, err := collection.Find(context.Background(), bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var books []model.Book
	if err := cursor.All(context.Background(), &books); err != nil {
		return nil, err
	}
	return books, nil
}

func (d *bookDAO) UpdateBook(id string, book *model.Book) error {
	collection := d.db.Collection("books")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": bson.M{
		"title":  book.Title,
		"author": book.Author,
	}}
	_, err = collection.UpdateOne(context.Background(), filter, update)
	return err
}
