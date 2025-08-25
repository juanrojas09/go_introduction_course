package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Id        uint   `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       *float64
	Address   Address
}

type Address struct {
	Contry string
	State  string
}

func main() {

	var age float64
	age = 21
	var u User
	u = User{1, "Juan@gmail.com", "Juan", "Pablo", &age, Address{"Arg", "Cba"}}
	fmt.Println(u)
	Examine(&u)
	fmt.Println(u)
}

func Examine(data interface{}) {

	p := fmt.Println
	t := reflect.TypeOf(data).Elem()
	v := reflect.ValueOf(data).Elem()
	k := t.Kind()
	if k == reflect.Struct {
		fmt.Println(v.NumField())
		for i := 0; i < v.NumField(); i++ {
			fmt.Printf(" El field es: %s y tipo \n", v.Field(i))
			// Solo editamos el campo Email
			if t.Field(i).Name == "Email" && v.Field(i).CanSet() {
				v.Field(i).Set(reflect.ValueOf("jp111@gmail.com"))
				fmt.Println("Email modificado por reflect!")
			}
			c := t.Field(i).Tag
			p(c)
			p(c.Get("json"))
		}
	} else {
		p(t)
		p(v)
		p(k)
	}

}
