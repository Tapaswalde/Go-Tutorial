package main

import "fmt"

// for , only loop in Go

func main() {

	// while loop
	// i:=1
	// for i<=3 {
	// 	fmt.Println(i)
	// 	i=i+1
	// }

	// infinte loop
	// for {
	// 	fmt.Println(1)
	// }

	// clasic for loop
	var i float32
	for i = 0; i < 3; i += 0.5 {
		if i == 2 {
			continue
		}
		fmt.Println(i)
	}

	// range

	for i := range 11 {
		fmt.Println(i)
	}

}
