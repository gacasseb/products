package router

import (
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"github.com/mytheresa/internal/categories"
	"github.com/mytheresa/internal/products"
)

func New(db *gorm.DB) *chi.Mux {
	router := chi.NewRouter()

	prodRepo := products.NewProductsRepository(db)
	prodHandler := products.NewCatalogHandler(prodRepo)

	catRepo := categories.NewRepository(db)
	catHandler := categories.NewHandler(catRepo)

	router.Route("/v1", func(router chi.Router) {
		router.Get("/catalog", prodHandler.HandleGet)
		router.Get("/catalog/{code}", prodHandler.HandleGetByCode)
		router.Get("/categories", catHandler.HandleGet)
		router.Post("/categories", catHandler.HandlePost)
	})

	return router
}
