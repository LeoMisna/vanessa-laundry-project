package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"vanessa-laundry-structured/internal/model"
)

var ErrInvalidOrderFilter = errors.New("invalid order filter")

type orderStore interface {
	List(context.Context, model.OrderFilter) ([]model.OrderSummary, error)
	Detail(context.Context, int64) (model.OrderDetail, error)
}

type OrderService struct {
	store orderStore
}

func NewOrderService(store orderStore) *OrderService {
	return &OrderService{store: store}
}

func (s *OrderService) List(ctx context.Context, filter model.OrderFilter) ([]model.OrderSummary, error) {
	filter.Search = strings.TrimSpace(filter.Search)
	if filter.Status != "" && !isLaundryStatus(filter.Status) {
		return nil, fmt.Errorf("%w: invalid laundry status %q", ErrInvalidOrderFilter, filter.Status)
	}
	from, err := parseOptionalDate(filter.DateFrom)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid start date: %v", ErrInvalidOrderFilter, err)
	}
	to, err := parseOptionalDate(filter.DateTo)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid end date: %v", ErrInvalidOrderFilter, err)
	}
	if !from.IsZero() && !to.IsZero() && from.After(to) {
		return nil, fmt.Errorf("%w: start date must not be after end date", ErrInvalidOrderFilter)
	}

	orders, err := s.store.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		orders[i].PaymentStatus = paymentStatus(orders[i].TotalAmount, orders[i].PaidAmount)
	}
	return orders, nil
}

func (s *OrderService) Detail(ctx context.Context, id int64) (model.OrderDetail, error) {
	if id <= 0 {
		return model.OrderDetail{}, fmt.Errorf("invalid order ID")
	}
	detail, err := s.store.Detail(ctx, id)
	if err != nil {
		return model.OrderDetail{}, err
	}
	detail.PaymentStatus = paymentStatus(detail.TotalAmount, detail.PaidAmount)
	detail.Outstanding = detail.TotalAmount - detail.PaidAmount
	return detail, nil
}

func parseOptionalDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", value)
}

func isLaundryStatus(status string) bool {
	switch status {
	case "Diterima", "Dicuci", "Dijemur/Disetrika", "Siap Diambil/Diantar", "Selesai":
		return true
	default:
		return false
	}
}

func paymentStatus(total, paid int64) string {
	if paid <= 0 {
		return "Belum Bayar"
	}
	if paid < total {
		return "Sebagian"
	}
	return "Lunas"
}
