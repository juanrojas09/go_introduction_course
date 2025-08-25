package main

import "fmt"

type MyStruct struct {
	ID   int
	Name string
}

func main() {
	var myInt int
	myInt = 2321

	var myPntInt *int
	myPntInt = &myInt
	fmt.Println("Variable original direccion")
	fmt.Println(&myInt)
	fmt.Println(myInt)
	fmt.Println("Puntero direccion")
	fmt.Println(myPntInt)
	fmt.Println(*myPntInt)
	*myPntInt = 3
	fmt.Println(myInt)
	fmt.Println(*myPntInt)

	incrementP(&myInt)
	println(myInt)

	var mySlice []int
	mySlice = append(mySlice, 1, 2, 3)
	fmt.Println("addrs: %p, values: %v\n", mySlice, mySlice)
	fmt.Println("addrs1: %p, addrs3: %p,addrs1: %p", &mySlice[0], &mySlice[1], &mySlice[2])

	updateSlice(mySlice)

	myStruct := &MyStruct{ID: 1, Name: "Test"}
	fmt.Println(&myStruct)
	fmt.Println(myStruct.ID)
	fmt.Println(myStruct.Name)

	updateStruct(myStruct)

	fmt.Println(myStruct.Name)
}

func increment(val int) {
	fmt.Println(&val)
	val++
}

func incrementP(val *int) {
	fmt.Println(val)
	*val++
}

func updateSlice(v []int) {
	fmt.Println("addrs: %p", v)
	fmt.Println("addrs1: %p, addrs3: %p,addrs1: %p", &v[0], &v[1], &v[2])
	v[0] = 12
}

func updateStruct(structr *MyStruct) {
	structr.Name = "jp"
}
