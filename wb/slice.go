package main

import "fmt"

func main() {
	var x []int // 0 0

	x = append(x, 0)  // 1 1
	x = append(x, 1)  // 2 2
	x = append(x, 2)  // 3 4 [0 1 2]
	y := append(x, 3) // 4 4 [0 1 2 4]
	z := append(x, 4) // 4 4 [0 1 2 4]
	fmt.Println(y, z)

	fmt.Println(len(y), len(y))

}
