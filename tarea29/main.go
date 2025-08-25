package main

import "fmt"

func main() {

	var code string
	codeMap := map[string]string{
		"10": "notebook",
		"15": "tv",
		"21": "heladera",
		"27": "monitor",
		"35": "camara",
	}
	var arrDescs []string

	for {
		fmt.Print("Por favor, ingresa un codigo: ")
		fmt.Scanln(&code)

		if code == "0" {
			fmt.Println("Los valores del array son: ", arrDescs)
			break
		}

		codeDescription, found := codeMap[code]
		if !found {
			arrDescs = append(arrDescs, "No Encontrado")
		}

		arrDescs = append(arrDescs, codeDescription)

	}

}
