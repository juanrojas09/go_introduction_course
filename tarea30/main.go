package main

import (
	"fmt"

	"github.com/juanrojas09/go_introduction_course/tarea30/matrix"
)

func main() {
	m, err := matrix.New([]float64{2, 7, 8, 4}, []float64{4, 4, 7}, []float64{5, 6, 1})
	fmt.Println(m)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	m.ValidateColumnSize()
	m.Print()
}
