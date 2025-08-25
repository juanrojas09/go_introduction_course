package main

import (
	"fmt"
)

func main() {
	// var myIntVar int

	myArr := [6]int{1, 2, 3, 5, 4, 3}
	fmt.Println(myArr)

	myArr2 := [3]int{1, 2, 3}
	fmt.Println(myArr2)

	fmt.Println()

	fmt.Println(len(myArr2))

	var slice1 []int
	fmt.Println(slice1)
	slice1 = append(slice1, 3)
	fmt.Println(slice1)

	//obtener una porcion
	slice2 := myArr[2:4] //basicamente tomo la referencia de larreglo de arriba
	// , a partir del indice 2 hasta 3 inclusive, lo guardo, no incluye el 4
	fmt.Println(slice2)

	fmt.Println(&myArr[3])
	fmt.Println(&slice2[1])

	slice2[1] = 2
	fmt.Println(myArr[3])
	fmt.Println(slice2[1])

}
