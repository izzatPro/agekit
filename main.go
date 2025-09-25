package main

import (
	"fmt"
	"time"
)

func main() {

	var birthdayYear int
	fmt.Print("Enter your birth year: ")
	fmt.Scan(&birthdayYear)

	currentYear := time.Now().Year()
	age := currentYear - birthdayYear
	fmt.Printf("Your are %d years old \n", age)

}
