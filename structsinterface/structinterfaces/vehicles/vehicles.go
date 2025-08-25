package vehicles

import "errors"

type Vehicle interface {
	Distance() float64
}

const (
	CarVehicle        = "CAR"
	MotorcycleVehicle = "MOTORCYCLE"
	TruckVehicle      = "TRUCK"
)

func New(v string, time int) (Vehicle, error) {

	switch v {
	case CarVehicle:
		return &Car{Time: time}, nil
	case MotorcycleVehicle:
		return &Motorcycle{Time: time}, nil
	case TruckVehicle:
		return &Truck{Time: time}, nil
	}

	return nil, errors.New("No se encontro estrategia concreta")
}

type Car struct {
	Time int
}

type Motorcycle struct {
	Time int
}

type Truck struct {
	Time int
}

func (c *Car) Distance() float64 {
	return 100 * (float64(c.Time) / 60)
}

func (m *Motorcycle) Distance() float64 {
	return 120 * (float64(m.Time) / 60)
}

func (t *Truck) Distance() float64 {
	return 80 * (float64(t.Time) / 60)
}
