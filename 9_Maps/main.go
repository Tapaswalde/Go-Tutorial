package main

import "fmt"
import "maps"

// map -> hashmap,dict ... etc
func main() {
	// creating map

	// m := make(map[string]string)

	// m["Tapas"] = "CSE"
	// for deleting
	// delete(m,"Tapas")
	// to empty map clear(m)

	// wihout make function
	m := map[string]int{"price":40,"weight":1}

	_ , ok := m["price"]
	
	if ok {
		fmt.Println("key exist")
	}else{
		fmt.Println("key does not exist")
	}

	m1 := map[string]int{"price":40,"phones":3}
	m2 := map[string]int{"price":40,"phones":3}

	fmt.Println(maps.Equal(m1,m2))

	fmt.Println(m)
}
