package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func getLanguages() (string, string, string) {
	return "golang", "java", "python"
}

func main() {
	s := add(4, 5)
	fmt.Println(s)
	x, y, z := getLanguages()
	fmt.Println(x)
	fmt.Println(y)
	fmt.Println(z)
}
