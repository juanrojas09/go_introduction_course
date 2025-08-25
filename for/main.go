package main

import "fmt"

func main() {
	sum := 0

	for i := 0; i < 10; i++ {
		sum++
		fmt.Println(sum)
		fmt.Println()
	}

	sum = 0
	for i := range 10 {
		sum++
		fmt.Printf("Vuelta %d: %d", i, sum)
		fmt.Println()
	}

	for sum < 20 {
		sum++
	}
	fmt.Println(sum)

	for {

		sum++
		if sum > 100 {
			break
		}
	}

	arr := []int{
		1, 2, 3, 4, 5, 6, 7,
	}
	for i, v := range arr {
		sum++
		fmt.Printf("Vuelta %d: %d", i, v)
		fmt.Println()
	}

	//recorrer mapa

	map2 := map[int]string{
		4: "juan",
		2: "igna",
	}
	for k, v := range map2 {
		fmt.Println(k)
		fmt.Println(v)
	}

	map3 := map[int][]int{
		4: {1, 2, 3, 4},
		2: {1, 2, 3, 33},
	}

	for k, v := range map3 {
		fmt.Println(k)
		for _, i := range v {
			fmt.Println(i)
		}
	}
}
