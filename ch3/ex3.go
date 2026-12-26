package main

import "fmt"

type Employee struct {
	firstName string
	lastName  string
	id        int64
}

func main() {
	var employee1 Employee = Employee{
		"Rohan",
		"Topno",
		1,
	}
	var employee2 Employee = Employee{
		firstName: "Name2",
		lastName:  "LastName2",
		id:        2,
	}
	var employee3 Employee

	employee3.firstName = "Name3"
	employee3.lastName = "LastName3"
	employee3.id = 3

	fmt.Println(employee1)
	fmt.Println(employee2)
	fmt.Println(employee3)

}
