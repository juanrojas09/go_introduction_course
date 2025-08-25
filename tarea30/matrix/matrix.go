package matrix

import (
	"fmt"
	"strconv"
	"strings"
)

type Matrix struct {
	isCuadratic bool
	tuples      []Tuples
	dimension   string
}

type Tuples struct {
	values []float64
}

func New(values ...[]float64) (*Matrix, error) {

	if len(values) == 0 {
		panic("No se pueden inicializar matrices vacias")
	}

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	var matrix Matrix
	for _, v := range values {
		var tuple Tuples
		tuple.values = v
		matrix.tuples = append(matrix.tuples, tuple)

	}

	return &Matrix{
		tuples: matrix.tuples,
	}, nil
}

func (m *Matrix) ValidateColumnSize() {
	matrixLen := len(m.tuples[0].values)
	rowCount := len(m.tuples)

	if rowCount != matrixLen {
		m.isCuadratic = false
		m.dimension = strconv.Itoa(rowCount) + "x" + strconv.Itoa(matrixLen)
	}
	m.isCuadratic = true
	m.dimension = strconv.Itoa(rowCount) + "x" + strconv.Itoa(matrixLen)

}

func (m Matrix) Print() {

	for _, t := range m.tuples {
		strValues := make([]string, len(t.values))
		for i, v := range t.values {
			strValues[i] = fmt.Sprintf("%g", v)
		}
		fmt.Printf("[ %s ]\n", strings.Join(strValues, " "))

	}
	fmt.Println(m.dimension)
	fmt.Println("Cuadratic:", m.isCuadratic)

}
