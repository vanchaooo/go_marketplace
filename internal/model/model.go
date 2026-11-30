package model

import (
	"time"
)

const (
	StatusPaid      = "Paid"
	StatusCancelled = "Cancelled"
)

type User struct {
	ID int64
	Name string
	CreatedAt time.Time
}

type Wallet struct {
	UserID int64
	Balance int64
}

type CartItem struct {
	ProductID int64
	Name string
	Quantity int64
	Price int64
}

type Cart struct {
	UserID int64
	Items []CartItem
}

type Product struct {
	ID int64
	Name string
	Price int64
	Stock int64
}

type OrderItem struct {
	ProductID int64
	Name      string
	Quantity  int64
	Price     int64
}

type Order struct {
	ID        int64
	UserID    int64
	Total     int64
	Status    string
	CreatedAt time.Time
	Items     []OrderItem
}