package main

import "fmt"

func main() {
	var age int
	fmt.Print("Enter your age: ")
	fmt.Scan(&age)
	if age < 18 && age > 0 {
		fmt.Println("You are not eligible to vote")
	} else if age >= 18 && age < 65 {
		fmt.Println("You are eligible to vote")
	} else {
		fmt.Println("Invalid age")
	}

	day := 3

	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Invalid day")
	}
}
