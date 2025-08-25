package main

import (
	"fmt"

	"github.com/juanrojas09/go_introduction_course/functions/function"
)

func main() {
	res := function.Add(1, 2)
	fmt.Println(res)

	v, err := function.Calc(function.SUB, 1, 2)
	//function.SUB son propiedades dentro del package (como si fuese una clase, definimos el enum dentro y las constantes)
	//son las propiedades dentro de la clase o package con el valor definido por el enum
	fmt.Println("value: ", v, "-Error: ", err)

	v, err = function.Calc(function.DIV, 1, 0)
	fmt.Println("value: ", v, "-Error: ", err)

	x, y := function.Split(20)
	fmt.Println("value: ", x, y)
}
