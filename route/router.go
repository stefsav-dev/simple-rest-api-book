package router

import (
	"book_management/handlers"
	"book_management/middleware"
	"book_management/storage"

	"github.com/go-chi/chi/v5"
)

func SetupRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.LoggerMiddleware)

	bookStore := storage.GetBookStore()
	bookHandler := handlers.NewBookHandler(bookStore)

	r.Route("/books", func(r chi.Router) {
		r.Get("/", bookHandler.GetAllBooks)
		r.Post("/", bookHandler.CreateBook)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", bookHandler.GetBookByID)
			r.Put("/", bookHandler.UpdateBook)
			r.Delete("/", bookHandler.DeleteBook)
		})
	})

	return r
}
