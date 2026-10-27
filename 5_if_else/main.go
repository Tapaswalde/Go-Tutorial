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

}
