package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	sender := flag.String("sender", "Rustam A.", "имя отправителя")
	amount := flag.Int("amount", 56000, "сумма")
	flag.Parse()
	name := strings.ToUpper(*sender)
	formattedAmount := formatNumber(*amount)

	fmt.Printf("%s сум поступили 🎉\n", formattedAmount)
	fmt.Printf("%s отправил вам деньги\n", name)
}

func formatNumber(n int) string {
	s := fmt.Sprintf("%d", n)
	var result string

	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += " "
		}
		result += string(ch)
	}
	return result
}
