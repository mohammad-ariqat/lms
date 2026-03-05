package main

import (
	"lms/internal/config"
	"lms/internal/controller"
	"lms/internal/dao"
	"lms/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {

	// i did not use wire
	client, err := config.ConnectMongoDB()
	if err != nil {
		panic(err)
	}
	db := client.Database("lms")
	bookController := controller.NewBookController(service.NewBookService(dao.NewBookDAO(db), dao.NewUserDAO(db)))
	rentalController := controller.NewRentalController(service.NewRentalService(dao.NewRentalDAO(db)))
	r := gin.Default()

	r.GET("/books", bookController.GetBooks)
	r.POST("/books", bookController.CreateBook)
	r.PUT("/books/:id", bookController.UpdateBook)

	r.POST("/rentals", rentalController.CreateRental)
	r.GET("/rentals", rentalController.GetRentals)
	r.PUT("/rentals/:id/return", rentalController.ReturnBook)
	// Listen on :8080
	r.Run(":8080")
}
