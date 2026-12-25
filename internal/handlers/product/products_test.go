package product

import (
	"context"
	"errors"
	"go-pet-shop/internal/handlers/product/mocks"
	"go-pet-shop/internal/models"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/mock"
)

// =======================
// Get All Products
// =======================

func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	m := mocks.NewProducts(t)
	m.On("GetAllProducts", mock.Anything).
		Return([]models.Product{{ID: 1, Name: "Dog Food"}}, nil)

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), m)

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
	m := mocks.NewProducts(t)
	m.On("GetAllProducts", mock.Anything).
		Return(nil, errors.New("DB error"))

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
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
	m := mocks.NewProducts(t)
	m.On("CreateProduct", mock.Anything, mock.AnythingOfType("models.Product")).
		Return(42, nil)

	body := strings.NewReader(`{"name":"Dog Food","price":100,"stock":5}`)
	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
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
	m := mocks.NewProducts(t)

	body := strings.NewReader(`{"name":1,"price":"100","stock":5}`)
	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestCreateProduct_Fail(t *testing.T) {
	m := mocks.NewProducts(t)
	m.On("CreateProduct", mock.Anything, mock.AnythingOfType("models.Product")).
		Return(0, errors.New("DB error"))

	body := strings.NewReader(`{"name":"Dog Food","price":100,"stock":5}`)
	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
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
	m := mocks.NewProducts(t)
	m.On("UpdateProduct", mock.Anything, mock.AnythingOfType("models.Product")).
		Return(nil)

	body := strings.NewReader(`{"name":"Cat Food","price":200,"stock":3}`)
	req := httptest.NewRequest(http.MethodPut, "/products/7", body)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product updated successfully") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	m := mocks.NewProducts(t)

	body := strings.NewReader(`{"name":"Cat Food","price":200,"stock":3`)
	req := httptest.NewRequest(http.MethodPut, "/products/7", body)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	m := mocks.NewProducts(t)
	m.On("UpdateProduct", mock.Anything, mock.AnythingOfType("models.Product")).
		Return(errors.New("DB error"))

	body := strings.NewReader(`{"name":"Cat Food","price":200,"stock":3}`)
	req := httptest.NewRequest(http.MethodPut, "/products/7", body)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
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
	m := mocks.NewProducts(t)
	m.On("DeleteProduct", mock.Anything, 7).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/products/7", nil)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product deleted successfully") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	m := mocks.NewProducts(t)

	req := httptest.NewRequest(http.MethodDelete, "/products/", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Product ID is required") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	m := mocks.NewProducts(t)
	m.On("DeleteProduct", mock.Anything, 7).Return(errors.New("DB error"))

	req := httptest.NewRequest(http.MethodDelete, "/products/7", nil)
	req = withID(req, "7")
	w := httptest.NewRecorder()

	handler := New(slog.Default(), m)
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
