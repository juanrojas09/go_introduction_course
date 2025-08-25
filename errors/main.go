package main

import (
	"fmt"

	"github.com/juanrojas09/go_introduction_course/errors/operator"
)

func main() {
	//  var err error
	//  err = errors.New("Error 404")

	z := operator.Div(4, 0)

	fmt.Println(z)

}
