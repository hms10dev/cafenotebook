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
	if preferredDrink == "Matcha" { return isMatchaGood
	} else if preferredDrink == "Coffee" { return isCoffeeGood
	}
	return false
	
}
