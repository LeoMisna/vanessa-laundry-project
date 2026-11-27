package handler

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"vanessa-laundry-structured/internal/model"
	"vanessa-laundry-structured/internal/service"
)

type handlerOrderStore struct{}

func (handlerOrderStore) List(context.Context, model.OrderFilter) ([]model.OrderSummary, error) {
	return []model.OrderSummary{}, nil
}

func (handlerOrderStore) Detail(context.Context, int64) (model.OrderDetail, error) {
	return model.OrderDetail{
		OrderSummary: model.OrderSummary{
			Number:        "VAN-TEST-01",
			CustomerName:  "Pelanggan Uji",
			EntryDate:     time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
			EstimatedDate: time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC),
			Status:        "Diterima",
			TotalAmount:   12000,
			PaymentStatus: "Belum Bayar",
		},
		Lines: []model.OrderLine{{ServiceName: "Cuci Setrika", Quantity: 3, UnitPrice: 4000, Subtotal: 12000}},
	}, nil
}

func TestOrderRoutesRequireAndUseProvidedMiddleware(t *testing.T) {
	templates, err := template.ParseFiles(
		filepath.Join("..", "..", "templates", "pages", "orders.html"),
		filepath.Join("..", "..", "templates", "pages", "order_detail.html"),
	)
	if err != nil {
		t.Fatalf("parse order templates: %v", err)
	}
	orders := service.NewOrderService(handlerOrderStore{})
	orderHandler, err := NewOrderHandler(orders, templates)
	if err != nil {
		t.Fatalf("create order handler: %v", err)
	}

	mux := http.NewServeMux()
	protected := 0
	err = RegisterOrderRoutes(mux, orderHandler, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			protected++
			w.Header().Set("X-Auth-Middleware", "applied")
			next.ServeHTTP(w, r)
		})
	})
	if err != nil {
		t.Fatalf("register routes: %v", err)
	}

	for _, path := range []string{"/orders", "/orders/detail?id=1"} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Header().Get("X-Auth-Middleware") != "applied" {
			t.Errorf("%s was not passed through the provided middleware", path)
		}
		if response.Code != http.StatusOK {
			t.Errorf("%s status = %d, want %d; body: %s", path, response.Code, http.StatusOK, response.Body.String())
		}
	}
	if protected != 2 {
		t.Errorf("middleware called %d times, want 2", protected)
	}
}
