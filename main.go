package main

import "fmt"

func main() {
	rubles := 2500
	usdRate := 90.25
	var rublesInDollar = float64(rubles) / usdRate

	fmt.Printf("%d рублей по курсу %.2f = %.2f", rubles, usdRate, rublesInDollar)
}
