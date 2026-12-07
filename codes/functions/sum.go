package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func sub(a int, b int) int {
	return a - b
}

func calculate(a int, b int) (int, int) {
	sum := a + b
	difference := a - b

	return sum, difference
}

func greet(name string) {
	fmt.Println("Hello", name)
}

func main() {
	result := add(10, 20)
	subtract := sub(20, 10)
	s, d := calculate(10, 5)
	fmt.Println("Sum:", result)
	fmt.Println("Difference:", subtract)
	fmt.Printf("Calculation:%d,%d", s, d)
	greet("Anshika")
}
