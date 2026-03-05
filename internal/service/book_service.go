package service

import (
	"errors"
	"lms/internal/dao"
	"lms/internal/model"
)

type BookService interface {
	CreateBook(userID string, book *model.Book) error
	GetBooks() ([]model.Book, error)
	UpdateBook(userID, id string, book *model.Book) error
}

type bookService struct {
	dao     dao.BookDAO
	userDAO dao.UserDAO
}

func NewBookService(d dao.BookDAO, u dao.UserDAO) BookService {
	return &bookService{dao: d, userDAO: u}
}

func (s *bookService) CreateBook(userID string, book *model.Book) error {
	ok, err := s.userDAO.IsAdmin(userID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("admin access required")
	}
	return s.dao.CreateBook(book)
}

func (s *bookService) GetBooks() ([]model.Book, error) {
	return s.dao.GetBooks()
}

func (s *bookService) UpdateBook(userID, id string, book *model.Book) error {
	ok, err := s.userDAO.IsAdmin(userID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("admin access required")
	}
	return s.dao.UpdateBook(id, book)
}
