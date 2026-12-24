package main

import "fmt"

func main() {

	// nums := []int{6, 7, 8, 9, 20}

	// sum := 0

	// for _, num := range nums {
	// 	sum += num
	// 	fmt.Println(num)
	// }

	// fmt.Println(sum)

	m := map[string]string{"fname":"john","Income":"doe"}

	for k, v := range m {
		fmt.Println(k,v)
	}

	// c is not char , it is rune, we will learn about it in upcoming class
	for i, c := range "#olang" {
		fmt.Printf("At %d index %c\n",i,c)
	}

}
