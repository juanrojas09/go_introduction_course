package main

import "fmt"

func main() {
	m1 := make(map[int]string)
	m1[1] = "a"
	m1[2] = "b"
	fmt.Println(m1)

	for i := range m1 {
		fmt.Println(i)
	}

	delete(m1, 1)
	fmt.Println(m1)

	m1[2] = "A2"
	fmt.Println(m1)

	v, ok := m1[9]
	fmt.Println(v)
	fmt.Println(ok)

}
