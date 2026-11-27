package service

import (
	"context"
	"errors"
	"testing"

	"vanessa-laundry-structured/internal/model"
)

type testOrderStore struct {
	listOrders []model.OrderSummary
	detail     model.OrderDetail
	listErr    error
	detailErr  error
	listCalls  int
}

func (s *testOrderStore) List(_ context.Context, _ model.OrderFilter) ([]model.OrderSummary, error) {
	s.listCalls++
	return s.listOrders, s.listErr
}

func (s *testOrderStore) Detail(_ context.Context, _ int64) (model.OrderDetail, error) {
	return s.detail, s.detailErr
}

func TestOrderServiceListValidatesDateRangeBeforeQuery(t *testing.T) {
	store := &testOrderStore{}
	service := NewOrderService(store)

	_, err := service.List(context.Background(), model.OrderFilter{
		DateFrom: "2025-03-02",
		DateTo:   "2025-03-01",
	})
	if err == nil {
		t.Fatal("expected invalid date range error")
	}
	if store.listCalls != 0 {
		t.Fatalf("repository called %d times for invalid filter", store.listCalls)
	}
}

func TestOrderServiceListDerivesPaymentStatusFromPayments(t *testing.T) {
	store := &testOrderStore{
		listOrders: []model.OrderSummary{
			{TotalAmount: 10000, PaidAmount: 0},
			{TotalAmount: 10000, PaidAmount: 4000},
			{TotalAmount: 10000, PaidAmount: 10000},
		},
	}
	service := NewOrderService(store)

	orders, err := service.List(context.Background(), model.OrderFilter{Status: "Dicuci"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	want := []string{"Belum Bayar", "Sebagian", "Lunas"}
	for i := range want {
		if orders[i].PaymentStatus != want[i] {
			t.Errorf("order %d payment status = %q, want %q", i, orders[i].PaymentStatus, want[i])
		}
	}
}

func TestOrderServiceDetailCalculatesBalance(t *testing.T) {
	store := &testOrderStore{detail: model.OrderDetail{
		OrderSummary: model.OrderSummary{TotalAmount: 15000, PaidAmount: 5000},
	}}
	service := NewOrderService(store)

	detail, err := service.Detail(context.Background(), 42)
	if err != nil {
		t.Fatalf("Detail returned error: %v", err)
	}
	if detail.Outstanding != 10000 || detail.PaymentStatus != "Sebagian" {
		t.Fatalf("detail balance/status = %d/%q, want 10000/ Sebagian", detail.Outstanding, detail.PaymentStatus)
	}
}

func TestOrderServiceDetailPropagatesNotFound(t *testing.T) {
	store := &testOrderStore{detailErr: model.ErrOrderNotFound}
	service := NewOrderService(store)

	_, err := service.Detail(context.Background(), 42)
	if !errors.Is(err, model.ErrOrderNotFound) {
		t.Fatalf("Detail error = %v, want ErrOrderNotFound", err)
	}
}
