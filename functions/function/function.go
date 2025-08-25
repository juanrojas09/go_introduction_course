package function

import "errors"

type Operation int

const (
	SUM Operation = iota // es como un enum
	SUB
	MUL
	DIV
)

func Add(x int, y int) int {
	return x + y
}

func Calc(op Operation, x, y float64) (float64, error) {
	switch op {
	case SUM:
		return x + y, nil
	case DIV:
		if y == 0 {
			return 0, errors.New("y debe ser mayor a 0")
		}
		return x / y, nil
	case SUB:
		return x - y, nil
	case MUL:
		return x * y, nil

	}
	return 0, nil
}

func Split(v int) (x, y int) {
	x = 4 / 2
	y = 3 / 2
	return
}

func MSum(values ...int) int {
	//recorro con for los valores
	return 1
}
