package main

import "fmt"

func main() {
    // Constants
    const shopName = "GO COFFEE SHOP"
    const discountPercent = 10

    // Product information
    espressoName := "Espresso"
    espressoPrice := 25000

    cappuccinoName := "Cappuccino"
    cappuccinoPrice := 45000

    latteName := "Latte"
    lattePrice := 40000

    // Display menu
    fmt.Println("====================================")
    fmt.Println(shopName)
    fmt.Println("====================================")

    fmt.Printf("1. %s - %d VND\n", espressoName, espressoPrice)
    fmt.Printf("2. %s - %d VND\n", cappuccinoName, cappuccinoPrice)
    fmt.Printf("3. %s - %d VND\n", latteName, lattePrice)

    // Declare quantity variables
    var espressoQuantity int
    var cappuccinoQuantity int
    var latteQuantity int

    // Read user input
    fmt.Print("Enter Espresso quantity: ")
    fmt.Scan(&espressoQuantity)

    fmt.Print("Enter Cappuccino quantity: ")
    fmt.Scan(&cappuccinoQuantity)

    fmt.Print("Enter Latte quantity: ")
    fmt.Scan(&latteQuantity)

    // Calculate product totals
    espressoTotal := espressoPrice * espressoQuantity
    cappuccinoTotal := cappuccinoPrice * cappuccinoQuantity
    latteTotal := lattePrice * latteQuantity

    // Calculate order total
    subtotal := espressoTotal + cappuccinoTotal + latteTotal
    discount := subtotal * discountPercent / 100
    finalTotal := subtotal - discount

    // Display invoice
    fmt.Println("\n====================================")
    fmt.Println("INVOICE")
    fmt.Println("====================================")

    fmt.Printf("%-12s x%d %10d VND\n", espressoName, espressoQuantity, espressoTotal)
    fmt.Printf("%-12s x%d %10d VND\n", cappuccinoName, cappuccinoQuantity, cappuccinoTotal)
    fmt.Printf("%-12s x%d %10d VND\n", latteName, latteQuantity, latteTotal)

    fmt.Println("------------------------------------")
    fmt.Printf("Subtotal: %d VND\n", subtotal)
    fmt.Printf("Discount (%d%%): %d VND\n", discountPercent, discount)
    fmt.Printf("Final Total: %d VND\n", finalTotal)
    fmt.Println("====================================")
}