package main

import "fmt"

func main() {

	fmt.Println("1.For Loop")
	for i := 1; i < 5; i++ {
		fmt.Println(i)
	}

	i := 1
	fmt.Println("2.While Loop")
	for i < 5 {
		fmt.Println(i)
		i++
	}

}
