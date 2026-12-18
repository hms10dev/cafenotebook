package main

import "testing"

func TestShouldGo(t *testing.T) {
	tests := []struct {
		name           string
		preferredDrink string
		isMatchaGood   bool
		isCoffeeGood   bool
		want           bool
	}{
		{"Lume", "Coffee", false, false, false},
		{"Baladi", "Matcha", true, false, true},
		{"Cafe Comma", "matcha", false, true, false},
		{"Cafe OnTen", "Matcha", true, true, true},
		{"Cafe Maiko", "Coffee", true, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldGo(tt.preferredDrink, tt.isMatchaGood, tt.isCoffeeGood)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
