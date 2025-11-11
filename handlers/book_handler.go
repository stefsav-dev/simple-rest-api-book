package handlers

import (
	"book_management/models"
	"book_management/storage"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type BookHandler struct {
	store storage.BookStore
}

func NewBookHandler(store storage.BookStore) *BookHandler {
	return &BookHandler{store: store}
}

func (h *BookHandler) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	books := h.store.GetAllBooks()
	SendJSONResponse(w, http.StatusOK, books)
}

func (h *BookHandler) GetBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	book, err := h.store.GetBookByID(id)
	if err != nil {
		SendErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}

	SendJSONResponse(w, http.StatusOK, book)
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if book.Title == "" || book.Author == "" || book.PublishedYear == 0 {
		SendErrorResponse(w, http.StatusBadRequest, "Title, author, and published_year are required")
		return
	}

	newBook := h.store.AddBook(book)
	SendJSONResponse(w, http.StatusCreated, newBook)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if book.Title == "" || book.Author == "" || book.PublishedYear == 0 {
		SendErrorResponse(w, http.StatusBadRequest, "Title, author, and published_year are required")
		return
	}

	updatedBook, err := h.store.UpdateBook(id, book)
	if err != nil {
		SendErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}

	SendJSONResponse(w, http.StatusOK, updatedBook)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	if err := h.store.DeleteBook(id); err != nil {
		SendErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}

	SendJSONResponse(w, http.StatusOK, map[string]string{"message": "Book deleted successfully"})
}
