package main

import "fmt"

func main() {
	var marks [5]int

	marks[0] = 80
	marks[1] = 90
	marks[2] = 75
	marks[3] = 85
	marks[4] = 95

	fmt.Println(marks)

	fmt.Println(marks[0])
	fmt.Println(marks[2])

	fmt.Println("Length of array:%d", len(marks))

	fmt.Println("Enter the marks of 5 subjects:")
	for i := 0; i < 5; i++ {
		fmt.Scan(&marks[i])
	}
	fmt.Println(marks)
}
