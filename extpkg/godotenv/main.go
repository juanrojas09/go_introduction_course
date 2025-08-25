package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("otherFolder/.dbEnv")

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(os.Getenv("DB_ENV"))

	myEnv, err := godotenv.Read("otherFolder/.dbEnv")
	fmt.Println(myEnv)
	err = godotenv.Overload()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(os.Getenv("DB_ENV"))

}
