package products

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/api"
)

type Response struct {
	Products []ProductDTO `json:"products"`
	Total    int64        `json:"total"`
}

type CategoryDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ProductDTO struct {
	Code     string      `json:"code"`
	Price    float64     `json:"price"`
	Category CategoryDTO `json:"category"`
}

type VariantDTO struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type ProductDetailsDTO struct {
	Code     string       `json:"code"`
	Price    float64      `json:"price"`
	Category CategoryDTO  `json:"category"`
	Variants []VariantDTO `json:"variants"`
}

type ProductRepository interface {
	GetAllProducts(limit, offset int, filter ProductFilter) ([]Product, int64, error)
	GetProductByCode(code string) (*Product, error)
}

type CatalogHandler struct {
	repo ProductRepository
}

func NewCatalogHandler(r ProductRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	// Parse pagination
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}

	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Parse filters
	category := r.URL.Query().Get("category")
	priceLessThanStr := r.URL.Query().Get("priceLessThan")

	var priceLessThan *float64
	if priceLessThanStr != "" {
		if p, err := strconv.ParseFloat(priceLessThanStr, 64); err == nil {
			priceLessThan = &p
		}
	}

	filter := ProductFilter{
		Category:      category,
		PriceLessThan: priceLessThan,
	}

	res, total, err := h.repo.GetAllProducts(limit, offset, filter)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	products := make([]ProductDTO, len(res))
	for i, p := range res {
		products[i] = ProductDTO{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
			Category: CategoryDTO{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		}
	}

	response := Response{
		Products: products,
		Total:    total,
	}

	api.OKResponse(w, response)
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		api.ErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	productPrice := product.Price.InexactFloat64()
	variants := make([]VariantDTO, len(product.Variants))
	for i, v := range product.Variants {
		var price float64
		if v.Price.Valid {
			price = v.Price.Decimal.InexactFloat64()
		} else {
			price = productPrice
		}
		variants[i] = VariantDTO{
			SKU:   v.SKU,
			Name:  v.Name,
			Price: price,
		}
	}

	response := ProductDetailsDTO{
		Code:  product.Code,
		Price: productPrice,
		Category: CategoryDTO{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants: variants,
	}

	api.OKResponse(w, response)
}
