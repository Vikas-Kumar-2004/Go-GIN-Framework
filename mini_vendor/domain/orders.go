package domain

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID        uuid.UUID   `json:"id"`
	Amount    float64     `json:"amount"`
	Status    string      `json:"status"`
	Items     []OrderItem `json:"items,omitempty"` // Ye One-to-Many Relationship hai.
	CreatedAt time.Time   `json:"created_at"`
}

type OrderItem struct {
	ID      uuid.UUID `json:"id"`
	OrderID uuid.UUID `json:"order_id"` //OrderID batata hai ki ye item kis order ka hai. // -- FK -> orders.id
	Name    string    `json:"name"`
	Qty     int       `json:"qty"`
}

/*
Orders Table
------------
ID
1001

OrderItems Table
----------------
ID   OrderID   Name
1    1001      Laptop
2    1001      Mouse
3    1001      Keyboard

1. Create an Order


{
  "amount": 150.50,
  "items": [
    {
      "name": "Organic Apples",
      "qty": 5
    },
    {
      "name": "Fresh Milk",
      "qty": 2
    }
  ]
}












*/
