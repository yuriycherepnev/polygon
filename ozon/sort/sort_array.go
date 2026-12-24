package main

import (
	"fmt"
	"sort"
)

func main() {
	arr := []int{5, 2, 8, 1, 3}

	sort.Ints(arr)

	fmt.Println(arr)
}
