package product_handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/anton-chornobai/beton.git/internal/modules/product/application"
)

type ProductPostRequest struct {
	Price         int      `schema:"price"`
	Title         string   `schema:"title"`
	Type          string   `schema:"type"`
	Status        string   `schema:"status"`
	Color         *string  `schema:"color"`
	Description   *string  `schema:"description"`
	StockQuantity *int     `schema:"stock_quantity"`
	Weight        *int     `schema:"weight"`
	Rating        *int     `schema:"rating"`
	SizeWidth     *int     `schema:"width"`
	SizeHeight    *int     `schema:"height"`
	File          *os.File `schema:"-"`
}

const imageMaxSize = 10 << 20

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	r.Body = http.MaxBytesReader(w, r.Body, imageMaxSize)

	if err := r.ParseMultipartForm(10 << 20); err != nil {

		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(
				w,
				"request body exceeds 10 MiB",
				http.StatusRequestEntityTooLarge,
			)
			return
		}

		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	if r.MultipartForm == nil {
		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	defer r.MultipartForm.RemoveAll()

	parsedProduct := new(ProductPostRequest)

	if err := decoder.Decode(parsedProduct, r.PostForm); err != nil {
		http.Error(w, "invalid product data", http.StatusBadRequest)
		return
	}

	headers := r.MultipartForm.File["attachments"]

	if len(headers) == 0 {
		http.Error(w, "at least one image is required", http.StatusBadRequest)
		return
	}

	productInput := application.CreateProductInput{
		Price:         parsedProduct.Price,
		Title:         parsedProduct.Title,
		Type:          parsedProduct.Type,
		Status:        parsedProduct.Status,
		Color:         parsedProduct.Color,
		Description:   parsedProduct.Description,
		StockQuantity: parsedProduct.StockQuantity,
		Weight:        parsedProduct.Weight,
		Rating:        parsedProduct.Rating,
		SizeWidth:     parsedProduct.SizeWidth,
		SizeHeight:    parsedProduct.SizeHeight,
	}

	var fileInputs []application.FileInput

	for _, header := range headers {
		file, err := header.Open()
		if err != nil {
			http.Error(w, "failed to open uploaded file", http.StatusBadRequest)
			return
		}

		fileInputs = append(fileInputs, application.FileInput{
			Reader:      file,
			ContentType: header.Header.Get("Content-Type"),
			Filename:    header.Filename,
		})
	}

	defer func() {
		for _, file := range fileInputs {
			if closer, ok := file.Reader.(io.Closer); ok {
				_ = closer.Close()
			}
		}
	}()

	product, err := h.ProductService.Create(ctx, productInput, fileInputs)
	if err != nil {
		h.logger.Error("failed to create product", "error", err)
		http.Error(w, "failed to create product", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(map[string]any{
		"data": product,
	}); err != nil {
		h.logger.Error("failed to encode product response", "error", err)
	}
}
