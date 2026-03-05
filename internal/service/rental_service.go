package service

import (
	"lms/internal/dao"
	"lms/internal/model"
)

type RentalService interface {
	CreateRental(userID, bookID string) error
	GetRentals() ([]model.Rental, error)
	ReturnBook(rentalID string) error
}

type rentalService struct {
	dao dao.RentalDAO
}

func NewRentalService(d dao.RentalDAO) RentalService {
	return &rentalService{dao: d}
}

func (s *rentalService) CreateRental(userID, bookID string) error {
	return s.dao.CreateRental(userID, bookID)
}

func (s *rentalService) GetRentals() ([]model.Rental, error) {
	return s.dao.GetRentals()
}

func (s *rentalService) ReturnBook(rentalID string) error {
	return s.dao.ReturnBook(rentalID)
}
