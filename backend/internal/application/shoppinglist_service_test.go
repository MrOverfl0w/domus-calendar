package application

import (
	"testing"

	"domus-calendar/backend/internal/domain/products"
)

func TestShoppingListAutoPopulate(t *testing.T) {
	productRepo := &fakeProductRepo{items: map[string]*products.Product{
		"p1": {ID: "p1", Name: "Milk", RecurrentShopping: true, InStock: false},
		"p2": {ID: "p2", Name: "Rice", RecurrentShopping: true, InStock: true},
	}}
	shoppingRepo := &fakeShoppingRepo{}
	svc := NewShoppingListService(shoppingRepo, productRepo)

	list, err := svc.AutoPopulateOutOfStock()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list.ProductIDs) != 1 || list.ProductIDs[0] != "p1" {
		t.Fatalf("unexpected shopping list content: %+v", list.ProductIDs)
	}
}