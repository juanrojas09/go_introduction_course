package main

import (
	"fmt"
)

func main() {
	yearsOld := 32
	fmt.Println("Operators")
	fmt.Println(yearsOld > 30)

	if yearsOld > 18 && yearsOld != 32 {
		fmt.Println("Es mas grande")
	} else {
		fmt.Println("Es mas grande, pero no 32")
	}

}
