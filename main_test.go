
package main

import "testing"

func resetItems() {
	items = []Item{}
}

func TestAddItem(t *testing.T) {
	resetItems()
	err := addItem(Item{ID: 1, Name: "Pen", Quantity: 10, Price: 5})
	if err != nil {
		t.Fatalf("expected item to be added, got %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
}

func TestUpdateItem(t *testing.T) {
	resetItems()
	_ = addItem(Item{ID: 2, Name: "Book", Quantity: 3, Price: 50})
	if err := updateItem(2, 5, 60); err != nil {
		t.Fatal(err)
	}
	if items[0].Quantity != 5 || items[0].Price != 60 {
		t.Fatal("item was not updated correctly")
	}
}

func TestRemoveItem(t *testing.T) {
	resetItems()
	_ = addItem(Item{ID: 3, Name: "Pencil", Quantity: 4, Price: 2})
	if err := removeItem(3); err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty inventory, got %d items", len(items))
	}
}
