package handler

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

	"vanessa-laundry-structured/internal/model"
	"vanessa-laundry-structured/internal/service"
)

type OrderHandler struct {
	orders    *service.OrderService
	templates *template.Template
}

func NewOrderHandler(orders *service.OrderService, templates *template.Template) (*OrderHandler, error) {
	if orders == nil {
		return nil, errors.New("order service is required")
	}
	if templates == nil {
		return nil, errors.New("order templates are required")
	}
	return &OrderHandler{orders: orders, templates: templates}, nil
}

func RegisterOrderRoutes(mux *http.ServeMux, handler *OrderHandler, protect func(http.Handler) http.Handler) error {
	if mux == nil || handler == nil || protect == nil {
		return errors.New("mux, order handler, and authentication middleware are required")
	}
	mux.Handle("/orders", protect(http.HandlerFunc(handler.List)))
	mux.Handle("/orders/detail", protect(http.HandlerFunc(handler.Detail)))
	return nil
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	filter := model.OrderFilter{
		Search:   r.URL.Query().Get("q"),
		Status:   r.URL.Query().Get("status"),
		DateFrom: r.URL.Query().Get("from"),
		DateTo:   r.URL.Query().Get("to"),
	}
	orders, err := h.orders.List(r.Context(), filter)
	if err != nil {
		if errors.Is(err, service.ErrInvalidOrderFilter) {
			http.Error(w, "filter tidak valid", http.StatusBadRequest)
			return
		}
		http.Error(w, "gagal memuat daftar order", http.StatusInternalServerError)
		return
	}
	if err := h.templates.ExecuteTemplate(w, "orders", struct {
		Filter model.OrderFilter
		Orders []model.OrderSummary
	}{Filter: filter, Orders: orders}); err != nil {
		http.Error(w, "gagal menampilkan daftar order", http.StatusInternalServerError)
	}
}

func (h *OrderHandler) Detail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID order tidak valid", http.StatusBadRequest)
		return
	}
	detail, err := h.orders.Detail(r.Context(), id)
	if errors.Is(err, model.ErrOrderNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "gagal memuat detail order", http.StatusInternalServerError)
		return
	}
	if err := h.templates.ExecuteTemplate(w, "order-detail", detail); err != nil {
		http.Error(w, "gagal menampilkan detail order", http.StatusInternalServerError)
	}
}
