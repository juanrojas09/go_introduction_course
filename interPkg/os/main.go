package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {

	p := fmt.Println
	myFileObj, err := os.Open("miFile.txt")
	if err != nil {
		p(err)
		os.Exit(1)
	}
	data := make([]byte, 100)
	d, _ := myFileObj.Read(data) // devuelve la cantidad de byte
	p(strconv.Itoa(d))

	env := os.Getenv("USERNAME")
	p(env)

	os.Setenv("MI_ENV", "MI_VALOR")
	p(os.Getenv("MI_ENV"))

	os.Setenv("ENV_EXIST", "")
	p(os.Getenv("ENV_EXIST"))

	os.Setenv("ENV_NOT_EXIST", "")
	p(os.Getenv("ENV_EXIST"))
}
