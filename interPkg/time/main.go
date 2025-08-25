package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println

	now := time.Now()
	p(now)

	then := time.Date(2019, 11, 17, 20, 58, 34344, 3, time.UTC)
	p(then)

	then = then.Add(time.Hour * 1)
	p(then)

	p(then.Day())

}
