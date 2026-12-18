package main

import "fmt"

func hello() string {
	return "Hello \n"
}

func main() {
	fmt.Print(hello())
	shouldGo("matcha", true, true)
}

func shouldGo(preferredDrink string, isMatchaGood, isCoffeeGood bool) bool {
	switch preferredDrink {
	case "Matcha": return isMatchaGood
	case "Coffee": return isCoffeeGood
	}
	return false
	
}
