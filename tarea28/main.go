package main

import (
	"fmt"
	"strconv"
)

func main() {

	var array []int
	for {
		var input int
		fmt.Print("Por favor, ingresa un numero: ")
		fmt.Scanln(&input)

		if input == 0 {
			break
		}
		array = append(array, input)

	}

	result := ""
	for i := range array {
		result += " " + strconv.Itoa(array[i])
	}

	fmt.Println("Los valores del array son:", result)

}
