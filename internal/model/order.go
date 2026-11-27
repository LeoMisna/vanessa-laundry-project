package model

import (
	"errors"
	"time"
)

var ErrOrderNotFound = errors.New("order not found")

type OrderFilter struct {
	Search   string
	Status   string
	DateFrom string
	DateTo   string
}

type OrderSummary struct {
	ID            int64
	Number        string
	CustomerName  string
	CustomerPhone string
	Services      string
	EntryDate     time.Time
	EstimatedDate time.Time
	Status        string
	TotalAmount   int64
	PaidAmount    int64
	PaymentStatus string
}

type OrderLine struct {
	ServiceName string
	Quantity    float64
	UnitPrice   int64
	Subtotal    int64
}

type StatusHistory struct {
	Status string
	Time   time.Time
	User   string
}

type Payment struct {
	Date   time.Time
	Method string
	Amount int64
	User   string
}

type OrderDetail struct {
	OrderSummary
	CustomerAddress string
	Notes           string
	Lines           []OrderLine
	StatusHistory   []StatusHistory
	Payments        []Payment
	Outstanding     int64
}
