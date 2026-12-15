package main

import (
	"fmt"

	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (deferred 1)")
	defer fmt.Println("closing report (deferred 2)")

	periods := make([]int, 3)

	for i := range periods {
		fmt.Printf("Enter loan period %d: ", i+1)

		if _, err := fmt.Scan(&periods[i]); err != nil {
			fmt.Println("Invalid input: enter an integer")
			return
		}
	}

	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid=%t (%s)\n", i+1, days, ok, msg)
	}

	reader := "teacher"

	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}
}
