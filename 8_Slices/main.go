package main

import "fmt"

// slice -> dynamic
// most used in go

func main() {
	// uninitialized slice is nil
	// var nums []int
	// fmt.Println(nums)
	// fmt.Println(len(nums))

	// using make func
	// make(data type,initial size,capacity)
	var nums = make([]int, 0, 5)
	fmt.Println(nums)
	fmt.Println(cap(nums))
	// adding element
	nums = append(nums, 100)
	nums = append(nums, 27)
	nums = append(nums, 69)
	nums = append(nums, 1000)
	fmt.Println(nums)
	fmt.Println(cap(nums))

	// without make fun
	// numu := []int{}
	
}
