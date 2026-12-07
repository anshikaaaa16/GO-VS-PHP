package main

import "fmt"

//TO BE NOTED- SLICING IS USED TO STORE VALUES IN A SINGLE VARIABLE BUT IT IS NOT FIXED SO DON'T CONFUSE IT WITH ARRAY
func main() {

	marks := []int{80, 90, 75}

	marks = append(marks, 85)
	marks = append(marks, 95)

	fmt.Println(marks)

	//removing element from slice
	marks = append(marks[:2], marks[3:]...)
	fmt.Println(marks)
}
