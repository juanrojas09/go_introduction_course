package operator

import "fmt"

func Div(x, y float64) float64 {

	defer func() {
		fmt.Println("In main defer")
		r := recover()
		if r != nil {
			fmt.Println(r)
		}

	}()

	return x / y

}
