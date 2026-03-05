package controller

import (
	"lms/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RentalController struct {
	service service.RentalService
}

func NewRentalController(s service.RentalService) *RentalController {
	return &RentalController{service: s}
}

func (c *RentalController) CreateRental(ctx *gin.Context) {
	userID := ctx.Query("user_id")
	bookID := ctx.Query("book_id")

	if err := c.service.CreateRental(userID, bookID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rental"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Rental created successfully"})

}

func (c *RentalController) GetRentals(ctx *gin.Context) {
	rentals, err := c.service.GetRentals()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve rentals"})
		return
	}

	ctx.JSON(http.StatusOK, rentals)
}

func (c *RentalController) ReturnBook(ctx *gin.Context) {
	rentalID := ctx.Param("id")

	if err := c.service.ReturnBook(rentalID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to return book"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Book returned successfully"})
}
