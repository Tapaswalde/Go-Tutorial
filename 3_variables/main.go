package main

import "fmt"

// name:="deepak" this cannot be used outside the function.

const age = 30 // constants can be used outside the function

// const grouping

const (
	port = 5000
	host = "localhost"
)

func main() {
	// var name string = "golang"

	//infer the type
	// var name = "golang"

	//short hand syntax (declare and assign at same time)
	name := "golang"

	var newname string

	newname = "Go"

	newname = "Python"

	fmt.Println(name)
	fmt.Println(newname)
	fmt.Println(age)
	fmt.Println(port, host)
}
