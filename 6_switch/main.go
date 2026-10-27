package main

import (
	"fmt"
	"time"
)

func main() {

	//Normal switch

	// i := 5

	// switch i {
	// case 1:
	// 	fmt.Println("one")
	// case 2:
	// 	fmt.Println("two")
	// case 3:
	// 	fmt.Println("Three")
	// case 4:
	// 	fmt.Println("Four")
	// default:
	// 	fmt.Println("Other")
	// }

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It is weekend")
	default:
		fmt.Println("It is weekday")
	}

	//type switch

	whoAmI := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Println("It's an Integer")
		case string:
			fmt.Println("It's a string")
		case bool:
			fmt.Println("It's a boolean")
		default:
			fmt.Println("Other")
		}
	}
	whoAmI(56.36)

}
