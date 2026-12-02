package main

import "fmt"

// Product represents an item in the product catalog.
type Product struct {
	ID        int
	Name      string
	Price     int
	Category  string
	Available bool
}

// OrderItem represents a product in a customer's order.
type OrderItem struct {
	Product  Product
	Quantity int
	Total    int
}

func main() {
	// =====================================
	// 1. Constants
	// =====================================

	const shopName = "GO COFFEE SHOP"
	const discountPercent = 10

	// =====================================
	// 2. Initialize Products
	// =====================================

	espresso := Product{
		ID:        1,
		Name:      "Espresso",
		Price:     25000,
		Category:  "Beverage",
		Available: true,
	}

	cappuccino := Product{
		ID:        2,
		Name:      "Cappuccino",
		Price:     45000,
		Category:  "Beverage",
		Available: true,
	}

	latte := Product{
		ID:        3,
		Name:      "Latte",
		Price:     40000,
		Category:  "Beverage",
		Available: true,
	}

	// =====================================
	// 3. Display Product Menu
	// =====================================

	fmt.Println("====================================")
	fmt.Println(shopName)
	fmt.Println("====================================")

	fmt.Printf("%d. %-12s %d VND\n",
		espresso.ID, espresso.Name, espresso.Price)

	fmt.Printf("%d. %-12s %d VND\n",
		cappuccino.ID, cappuccino.Name, cappuccino.Price)

	fmt.Printf("%d. %-12s %d VND\n",
		latte.ID, latte.Name, latte.Price)

	// =====================================
	// 4. Initialize Order Items
	// =====================================

	espressoOrder := OrderItem{
		Product: espresso,
	}

	cappuccinoOrder := OrderItem{
		Product: cappuccino,
	}

	latteOrder := OrderItem{
		Product: latte,
	}

	// =====================================
	// 5. Read Customer Input
	// =====================================

	fmt.Print("\nEnter Espresso quantity: ")
	fmt.Scan(&espressoOrder.Quantity)

	fmt.Print("Enter Cappuccino quantity: ")
	fmt.Scan(&cappuccinoOrder.Quantity)

	fmt.Print("Enter Latte quantity: ")
	fmt.Scan(&latteOrder.Quantity)

	// =====================================
	// 6. Calculate Order Item Totals
	// =====================================

	espressoOrder.Total =
		espressoOrder.Product.Price *
			espressoOrder.Quantity

	cappuccinoOrder.Total =
		cappuccinoOrder.Product.Price *
			cappuccinoOrder.Quantity

	latteOrder.Total =
		latteOrder.Product.Price *
			latteOrder.Quantity

	// =====================================
	// 7. Calculate Final Total
	// =====================================

	subtotal := espressoOrder.Total +
		cappuccinoOrder.Total +
		latteOrder.Total

	discount := subtotal * discountPercent / 100

	finalTotal := subtotal - discount

	// =====================================
	// 8. Display Invoice
	// =====================================

	fmt.Println("\n====================================")
	fmt.Println("INVOICE")
	fmt.Println("====================================")

	fmt.Printf("%-12s x%d %10d VND\n",
		espressoOrder.Product.Name,
		espressoOrder.Quantity,
		espressoOrder.Total,
	)

	fmt.Printf("%-12s x%d %10d VND\n",
		cappuccinoOrder.Product.Name,
		cappuccinoOrder.Quantity,
		cappuccinoOrder.Total,
	)

	fmt.Printf("%-12s x%d %10d VND\n",
		latteOrder.Product.Name,
		latteOrder.Quantity,
		latteOrder.Total,
	)

	fmt.Println("------------------------------------")

	fmt.Printf("Subtotal: %d VND\n", subtotal)

	fmt.Printf("Discount (%d%%): %d VND\n",
		discountPercent, discount)

	fmt.Printf("Final Total: %d VND\n", finalTotal)

	fmt.Println("====================================")
}
