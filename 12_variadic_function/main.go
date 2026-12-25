package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, num := range nums{
		total+=num
	}
	return total
}


func main() {
	// this is a variadic fun bcs accepts n or infinite number of parameters
	// function that accepts unlimited parameters
	fmt.Println(1,2,3,4,5)
	r := sum(1,2,5,8,99,63,66,96339,2)
	fmt.Println(r)
}