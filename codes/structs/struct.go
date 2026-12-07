package main

import "fmt"

//to be noted- GO DON'T HAVE CLASSES, IT USES STRUCTS INSTEAD. STRUCTS ARE USED TO STORE DATA OF DIFFERENT TYPES IN A SINGLE
// VARIABLE. IT IS SIMILAR TO A CLASS WITHOUT METHODS.
type Student struct {
	ID     int
	Name   string
	Age    int
	Course string
}

func main() {
	//TO THE NOTED: GO DOESN'T THROW ERROR IF YOU ENTER WRONG DATA TYPE, IT JUST ASSIGNS DEFAULT VALUE TO THAT VARIABLE. FOR EXAMPLE IF YOU ENTER STRING INSTEAD OF INT, IT WILL ASSIGN 0 TO THAT VARIABLE.

	student1 := Student{
		ID:     1,
		Name:   "Anshika",
		Age:    23,
		Course: "MCA",
	}

	fmt.Println("ID:", student1.ID)
	fmt.Println("Name:", student1.Name)
	fmt.Println("Age:", student1.Age)
	fmt.Println("Course:", student1.Course)

	var student2 Student
	fmt.Println("Enter Student ID:")
	fmt.Scanln(&student2.ID)
	fmt.Println("Enter Student Name:")
	fmt.Scanln(&student2.Name)
	fmt.Println("Enter Student Age:")
	fmt.Scanln(&student2.Age)
	fmt.Println("Enter Student Course:")
	fmt.Scanln(&student2.Course)

	fmt.Println("ID:", student2.ID)
	fmt.Println("Name:", student2.Name)
	fmt.Println("Age:", student2.Age)
	fmt.Println("Course:", student2.Course)

}
