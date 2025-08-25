package main

import (
	"fmt"

	"github.com/google/uuid"
)

func main() {
	id1 := uuid.New().String()
	fmt.Println(id1)
}
