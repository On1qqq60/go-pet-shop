package product

import (
	"context"
	"errors"
	"go-pet-shop/internal/models"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return []models.Product{
				{ID: 1, Name: "Dog Food"},
			}, nil
		},
	}

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Dog Food") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}
func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return nil, errors.New("DB error")
		},
	}

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to retrieve products") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {
	mok := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			return 42, nil
		},
	}

	body := strings.NewReader(`{"name":"Dog Food","price":100,"stock":5}`)
	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product created successfully") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"id":42`) {
		t.Fatalf("expected id 42 in body: %s", w.Body.String())
	}
}

func TestCreateProduct_BadRequest(t *testing.T) {
	mok := &ProductsMock{}

	body := strings.NewReader(`{"name":1,"price":"100","stock":5}`)
	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestCreateProduct_Fail(t *testing.T) {
	mok := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			return 0, errors.New("DB error")
		},
	}

	body := strings.NewReader(`{"name":"Dog Food","price":100,"stock":5}`)
	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to create product") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	mok := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			return nil
		},
	}

	body := strings.NewReader(`{"name":"Cat Food","price":200,"stock":3}`)
	req := httptest.NewRequest(http.MethodPut, "/products/7", body)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product updated successfully") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	mok := &ProductsMock{}

	body := strings.NewReader(`{"name":"Cat Food","price":200,"stock":3`)
	req := httptest.NewRequest(http.MethodPut, "/products/7", body)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	mok := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			return errors.New("DB error")
		},
	}

	body := strings.NewReader(`{"name":"Cat Food","price":200,"stock":3}`)
	req := httptest.NewRequest(http.MethodPut, "/products/7", body)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to update product") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	mok := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/products/7", nil)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product deleted successfully") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	mok := &ProductsMock{}

	req := httptest.NewRequest(http.MethodDelete, "/products/", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product ID is required") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	mok := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return errors.New("DB error")
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/products/7", nil)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mok)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to delete product") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// withID кладёт параметр {id} в контекст запроса, как это сделал бы роутер chi.
func withID(req *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}
