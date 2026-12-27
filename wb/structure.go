/*
Выравнивание структур. Сколько весит эта структура?
*/

package main

import "fmt"

func main() {
	user := struct {
		balance       float64 // 8 байт
		isTestProfile bool    // 1 байт + 7 padding
		age           uint64  // 8 байт
		isDesktop     bool    // 1 байт + 7 padding
	}{
		balance:       1.0,
		isTestProfile: true,
		age:           22,
		isDesktop:     true,
	}

	fmt.Println(user)
	// Наивно: 8+1+8+1 = 18
	// Реально: 32 байта
}
