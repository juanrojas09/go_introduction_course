package main

import (
	"encoding/json"
	"fmt"

	"github.com/juanrojas09/go_introduction_course/structsinterface/structinterfaces/structs"
	"github.com/juanrojas09/go_introduction_course/structsinterface/structinterfaces/vehicles"
)

func main() {
	var p1 structs.Product
	p1.Id = 1
	p1.Name = "juan"
	p1.Type = structs.Type{
		Id:   1,
		Code: "Tipo A",
	}

	p2 := structs.Product{}

	fmt.Println(p1)
	fmt.Println(p2)

	p2 = structs.Product{
		Id:   2,
		Name: "juan",
		Type: structs.Type{
			Code:        "#33",
			Description: "222",
			Id:          1,
		},
		Price: 15.21,
		Count: 2,
		Tags:  []string{"33"},
	}
	fmt.Println(p2)

	p2 = structs.Product{
		Name: "JP",
		Id:   2,
	}
	fmt.Println(p2)

	p2 = structs.Product{
		Id:   4,
		Name: "juan",
		Type: structs.Type{
			Code:        "#33",
			Description: "222",
			Id:          1,
		},
		Price: 12.21,
		Count: 2,
		Tags:  []string{"hola", "sarrer"},
	}
	j, err := json.Marshal(p2)
	fmt.Println(j) //arreglo de bytes
	//convertir los bytes a json
	fmt.Println(string(j))
	fmt.Println(err)

	var products []structs.Product
	products = append(products, p1, p2)
	var prod structs.Product
	totalPrice := prod.TotalPrice()
	fmt.Println(totalPrice)

	p2.SetName2("jp")
	fmt.Println(p2)

	p2.AddTags("2", "a", "b")
	fmt.Println(p2)

	p3 := structs.Product{
		Id:   5,
		Name: "igna",
		Type: structs.Type{
			Code:        "#33",
			Description: "222",
			Id:          1,
		},
		Price: 10.21,
		Count: 2,
		Tags:  []string{"hola", "sarrer"},
	}

	var cart structs.Cart
	cart.AddProductToCart(p1, p2, p3)
	fmt.Println(cart)

	cart = structs.NewCart(1)
	cart.AddProductToCart(p3, p2)

	fmt.Println(cart)
	fmt.Println(cart.Total())

	//vehicles
	fmt.Println("Vehicles")
	var car vehicles.Car
	car.Time = 120
	fmt.Println(car.Distance())

	fmt.Println("Moto")
	var motorcycle vehicles.Motorcycle
	motorcycle.Time = 120
	fmt.Println(motorcycle.Distance())

	fmt.Println("Factory")
	vehicle, err := vehicles.New(vehicles.TruckVehicle, 100)
	fmt.Println(vehicle.Distance())
}
