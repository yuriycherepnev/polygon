/*
Выравнивание структур. Сколько весит эта структура?
*/

package main

import (
	"fmt"
	"unsafe"
)

func main() {
	user := struct {
		balance       float64
		isTestProfile bool
		age           uint64
		isDesktop     bool
	}{
		balance:       1.0,
		isTestProfile: true,
		age:           22,
		isDesktop:     true,
	}

	fmt.Println(unsafe.Sizeof(user))
	// Наивно: 8+1+8+1 = 18
	// Реально: 32 байта
}
