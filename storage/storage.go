package storage

import (
	"book_management/models"
	"sync"
)

type BookStore interface {
	GetAllBooks() []models.Book
	GetBookByID(id int) (*models.Book, error)
	AddBook(book models.Book) models.Book
	UpdateBook(id int, book models.Book) (*models.Book, error)
	DeleteBook(id int) error
}

type bookStore struct {
	books   map[int]models.Book
	counter int
	mu      sync.RWMutex
}

var (
	instance BookStore
	once     sync.Once
)

func GetBookStore() BookStore {
	once.Do(func() {
		instance = &bookStore{
			books:   make(map[int]models.Book),
			counter: 1,
		}
		// Data sample
		instance.AddBook(models.Book{
			Title:         "The Go Programming Language",
			Author:        "Alan A. A. Donovan & Brian W. Kernighan",
			PublishedYear: 2015,
		})
		instance.AddBook(models.Book{
			Title:         "Clean Code",
			Author:        "Robert C. Martin",
			PublishedYear: 2008,
		})
	})
	return instance
}

func (bs *bookStore) GetAllBooks() []models.Book {
	bs.mu.RLock()
	defer bs.mu.RUnlock()

	books := make([]models.Book, 0, len(bs.books))
	for _, book := range bs.books {
		books = append(books, book)
	}
	return books
}

func (bs *bookStore) GetBookByID(id int) (*models.Book, error) {
	bs.mu.RLock()
	defer bs.mu.RUnlock()

	book, exists := bs.books[id]
	if !exists {
		return nil, ErrBookNotFound
	}
	return &book, nil
}

func (bs *bookStore) AddBook(book models.Book) models.Book {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	book.ID = bs.counter
	bs.books[bs.counter] = book
	bs.counter++
	return book
}

func (bs *bookStore) UpdateBook(id int, book models.Book) (*models.Book, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	if _, exists := bs.books[id]; !exists {
		return nil, ErrBookNotFound
	}

	book.ID = id
	bs.books[id] = book
	return &book, nil
}

func (bs *bookStore) DeleteBook(id int) error {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	if _, exists := bs.books[id]; !exists {
		return ErrBookNotFound
	}

	delete(bs.books, id)
	return nil
}
