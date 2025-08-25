package main

import (
	"fmt"
	"strconv"
	"unsafe"
)

func main() {
	var myIntVar int
	myIntVar = -12
	fmt.Println("My variable is: ", myIntVar)

	var myUintVar uint //siempre positivos
	myUintVar = 1
	fmt.Println("mi variable positiva", myUintVar)

	var myStringVar string
	myStringVar = "Juan"
	fmt.Println(myStringVar)

	var myBoolvar bool
	myBoolvar = true
	fmt.Println(myBoolvar)

	fmt.Println("my variable address: ", &myStringVar) // para ver el espacio o direccion de memoria donde se almacena la var

	//asignar una valor a una var sin haberlka asignada

	myIntVar2 := 12
	fmt.Println(myIntVar2)

	//constantes

	const myName = "Juan"
	fmt.Println(myName)

	const myIntConst int = 21 //asignandole el tipo de dato

	var my8bitsIntBar int8
	fmt.Printf("type: %T, bytes: %d, bits: %d", my8bitsIntBar, unsafe.Sizeof(my8bitsIntBar), unsafe.Sizeof(my8bitsIntBar)*8)
	fmt.Println(" ")
	var my16bitsIntBar int16
	fmt.Printf("type: %T, bytes: %d, bits: %d", my16bitsIntBar, unsafe.Sizeof(my16bitsIntBar), unsafe.Sizeof(my16bitsIntBar)*8)
	fmt.Println(" ")
	var my32bitsIntBar int32
	fmt.Printf("type: %T, bytes: %d, bits: %d", my32bitsIntBar, unsafe.Sizeof(my32bitsIntBar), unsafe.Sizeof(my32bitsIntBar)*8)
	fmt.Println(" ")
	var my64bitsIntBar int64
	fmt.Printf("type: %T, bytes: %d, bits: %d", my64bitsIntBar, unsafe.Sizeof(my64bitsIntBar), unsafe.Sizeof(my64bitsIntBar)*8)

	fmt.Println(" ")
	var my32FloatVar float32
	fmt.Printf("type: %T, bytes: %d, bits: %d", my32FloatVar, unsafe.Sizeof(my32FloatVar), unsafe.Sizeof(my32FloatVar)*8)

	fmt.Println(" ")
	myStringVariable := "juan"
	fmt.Printf("type: %T, bytes: %d, bits: %d", myStringVariable, unsafe.Sizeof(myStringVariable), unsafe.Sizeof(myStringVariable)*8)

	{
		fmt.Println()
		floatVar := 33.11
		fmt.Printf("type: %T,value: %f\n", floatVar, floatVar)
		floatStrVar := fmt.Sprintf("%f", floatVar) //devuelve el tipo o variable que le pases a tipo string to string
		fmt.Printf("%T: , %s\n ", floatStrVar, floatStrVar)

		intVal1, err := strconv.ParseInt("aa11", 0, 64) //
		fmt.Printf("%d", intVal1)
		fmt.Println()
		fmt.Println(err)

		//para no uisar el error le ponemos el operador _

	}
	
	bytes()

}
