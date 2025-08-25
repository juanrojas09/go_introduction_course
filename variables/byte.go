package main

import (
	"fmt"
)

func bytes() {
	var A byte = 'A'
	var a byte = 's'
	var R byte = 82

	fmt.Println()
	fmt.Println(A)
	fmt.Println()
	fmt.Println(a)
	fmt.Println()
	fmt.Println(R)
	fmt.Println(string(a))

	ArrByte := []byte{65, 97, 82, 115}
	fmt.Println(string(ArrByte))
	fmt.Println(ArrByte)

	var ArrByte2 []byte
	ArrByte2 = []byte{75, 97, 82, 115}
	fmt.Println(string(ArrByte2))
	fmt.Println(ArrByte2)
	ArrByte2 = append(ArrByte2, '4')
	fmt.Println(string(ArrByte2))

}
