package main

import (
	"fmt"
	"sort"
)

func main() {
	slice := []string{"a", "b", "d", "c", "f", "e"}
	sort.Strings(slice)
	fmt.Printf("%+v\n", slice)
}
