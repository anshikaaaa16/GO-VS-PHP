package main

import "fmt"

func changeAge(age *int) {
	*age = 25
}

func main() {

	age := 23
	pointer := &age

	fmt.Println("Age:", age)
	fmt.Println("Address:", pointer)
	fmt.Println("Value through pointer:", *pointer)

	changeAge(&age)
	fmt.Println(age)
}
