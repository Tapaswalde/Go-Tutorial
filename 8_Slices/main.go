package main

import (
	"fmt"
)

// slice -> dynamic
// most used in go

func main() {
	// uninitialized slice is nil
	// var nums []int
	// fmt.Println(nums)
	// fmt.Println(len(nums))

	// using make func
	// make(data type,initial size,capacity)
	// var nums = make([]int, 0, 5)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// // adding element
	// nums = append(nums, 100)
	// nums = append(nums, 27)
	// nums = append(nums, 69)
	// nums = append(nums, 1000)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))

	// without make fun
	// numu := []int{}

	// copying nums
	// var n = make([]int, 0, 5)

	// n = append(n, 2)
	// var d = make([]int, len(nums))
	// copy(d, n)

	// fmt.Println(n, d)

	// var slice = []int{1, 2, 3}

	// fmt.Println(slice[0:2])

	// var nums1 = []int{1, 2, 3}
	// var nums2 = []int{1, 2}

	// fmt.Println(slices.Equal(nums1, nums2))

	var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(nums)
}
