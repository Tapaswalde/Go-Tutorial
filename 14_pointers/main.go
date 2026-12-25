package main

import "fmt"

func callByRef(num *int) {
	*num = 5
}

func changeNum(num int) {
	num = 5
	fmt.Println("In changeNum", num)
}

func main() {
	num := 1

	changeNum(num)

	callByRef(&num)

	fmt.Println("After changeNum in main", num)

	fmt.Println("After calling call by reference", num)
}
