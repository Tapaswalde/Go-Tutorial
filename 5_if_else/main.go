package main

import "fmt"

func main() {

	age := 18

	if age >= 18 {
		fmt.Println("Person is an adult")
	} else if age >= 12 {
		fmt.Println("Person is Tennager")
	} else {
		fmt.Println("Person is not an adult")
	}

	var role = "admin"
	var hasPermission = true

	if role == "admin" && hasPermission {
		fmt.Println("Access Granted")
	}

	if wt := 107; wt >= 100 {
		fmt.Println("Person is overweight,", wt, "kgs")
	}

	// Go does not have ternary operator , so use normal if else.

}
