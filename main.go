package main

import "fmt"

const shopName = "Go CoffeeShop"

func main() {
	items := []string{"Espresso", "Latte", "Cappuccino", "Mocha"}
	prices := []string{"25000 VND", "45000 VND", "40000 VND", "50000 VND"}
	fmt.Println("Welcome to", shopName, "!")

	fmt.Println(items[0], "-", prices[0])

}
