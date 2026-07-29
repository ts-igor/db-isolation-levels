package main

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

type Warehouse struct {
	ID       int
	Name     string
	Location string
}

func (w *Warehouse) String() string {
	return fmt.Sprintf("Warehouse{ ID: %d, Name: '%s', Location: '%s' }", w.ID, w.Name, w.Location)
}

type Product struct {
	ID    int
	SKU   string
	Name  string
	Price float64
}

func (p *Product) String() string {
	return fmt.Sprintf("Product{ ID: %d, SKU: '%s', Name: '%s', Price: %f }", p.ID, p.SKU, p.Name, p.Price)
}

type Stock struct {
	ID          int
	WarehouseID int
	ProductID   int
	Quantity    int
	Reserved    int
	UpdatedAt   pgtype.Timestamptz
}

func (s *Stock) String() string {
	return fmt.Sprintf("Stock{ ID: %d, WarehouseID: %d, ProductID: %d, Quantity: %d, Reserved: %d, UpdatedAt: %s }",
		s.ID, s.WarehouseID, s.ProductID, s.Quantity, s.Reserved, s.UpdatedAt.Time)
}

type StockMovement struct {
	ID        int
	StockID   int
	ChangeQty int
	Reason    string
	CreatedAt pgtype.Timestamptz
}

func (m *StockMovement) String() string {
	return fmt.Sprintf("StockMovement{ ID: %d, StockID: %d, ChangeQty: %d, Reason: '%s', CreatedAt: %s }",
		m.ID, m.StockID, m.ChangeQty, m.Reason, m.CreatedAt.Time)
}
