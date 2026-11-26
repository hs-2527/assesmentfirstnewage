
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Item struct {
	ID       int
	Name     string
	Quantity int
	Price    float64
}

var items []Item

func addItem(item Item) error {
	if item.ID <= 0 || strings.TrimSpace(item.Name) == "" || item.Quantity < 0 || item.Price < 0 {
		return errors.New("invalid item details")
	}
	for _, existing := range items {
		if existing.ID == item.ID {
			return errors.New("item ID already exists")
		}
	}
	items = append(items, item)
	return nil
}

func updateItem(id int, quantity int, price float64) error {
	if quantity < 0 || price < 0 {
		return errors.New("quantity and price cannot be negative")
	}
	for i := range items {
		if items[i].ID == id {
			items[i].Quantity = quantity
			items[i].Price = price
			return nil
		}
	}
	return errors.New("item not found")
}

func removeItem(id int) error {
	for i, item := range items {
		if item.ID == id {
			items = append(items[:i], items[i+1:]...)
			return nil
		}
	}
	return errors.New("item not found")
}

func getSummary(list []Item) (float64, int) {
	var totalValue float64
	totalCount := 0
	for _, item := range list {
		totalValue += float64(item.Quantity) * item.Price
		totalCount += item.Quantity
	}
	return totalValue, totalCount
}

// A goroutine calculates the summary and sends the result through a channel.
func summaryInBackground(list []Item) (float64, int) {
	type result struct {
		value float64
		count int
	}
	ch := make(chan result)
	go func() {
		value, count := getSummary(list)
		ch <- result{value, count}
	}()
	answer := <-ch
	return answer.value, answer.count
}

func printItems() {
	if len(items) == 0 {
		fmt.Println("Inventory is empty.")
		return
	}
	fmt.Println("\nID\tName\tQuantity\tPrice")
	for _, item := range items {
		fmt.Printf("%d\t%s\t%d\t\t%.2f\n", item.ID, item.Name, item.Quantity, item.Price)
	}
}

func readInt(reader *bufio.Reader, message string) (int, error) {
	fmt.Print(message)
	input, err := reader.ReadString('\n')
	if err != nil && len(input) == 0 {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(input))
}

func readFloat(reader *bufio.Reader, message string) (float64, error) {
	fmt.Print(message)
	input, err := reader.ReadString('\n')
	if err != nil && len(input) == 0 {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(input), 64)
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n===== Inventory Management =====")
		fmt.Println("1. Add item")
		fmt.Println("2. View items")
		fmt.Println("3. Update item")
		fmt.Println("4. Remove item")
		fmt.Println("5. Show inventory summary")
		fmt.Println("6. Exit")

		choice, err := readInt(reader, "Enter your choice: ")
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		switch choice {
		case 1:
			id, e1 := readInt(reader, "Enter item ID: ")
			fmt.Print("Enter item name: ")
			name, e2 := reader.ReadString('\n')
			qty, e3 := readInt(reader, "Enter quantity: ")
			price, e4 := readFloat(reader, "Enter price: ")

			if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
				fmt.Println("Invalid input. Please try again.")
				continue
			}

			err := addItem(Item{id, strings.TrimSpace(name), qty, price})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Item added successfully.")
			}

		case 2:
			printItems()

		case 3:
			id, e1 := readInt(reader, "Enter item ID to update: ")
			qty, e2 := readInt(reader, "Enter new quantity: ")
			price, e3 := readFloat(reader, "Enter new price: ")

			if e1 != nil || e2 != nil || e3 != nil {
				fmt.Println("Invalid input.")
				continue
			}

			if err := updateItem(id, qty, price); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Item updated.")
			}

		case 4:
			id, err := readInt(reader, "Enter item ID to remove: ")
			if err != nil {
				fmt.Println("Invalid ID.")
				continue
			}

			if err := removeItem(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Item removed.")
			}

		case 5:
			value, count := summaryInBackground(items)
			fmt.Printf("Total quantity: %d\nTotal inventory value: Rs. %.2f\n", count, value)

		case 6:
			fmt.Println("Thank you!")
			return

		default:
			fmt.Println("Please select a choice from 1 to 6.")
		}
	}
}
