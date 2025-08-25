package main

import "fmt"

// Interfaz Strategy
type Comunicacion interface {
	Enviar(mensaje string)
}

// Implementación 1: Email
type Email struct {
	Direccion string
}

func (e *Email) Enviar(mensaje string) {
	fmt.Printf("Enviando email a %s: %s\n", e.Direccion, mensaje)
}

// Implementación 2: SMS
type SMS struct {
	Numero string
}

func (s *SMS) Enviar(mensaje string) {
	fmt.Printf("Enviando SMS a %s: %s\n", s.Numero, mensaje)
}

// Implementación 3: WhatsApp
type WhatsApp struct {
	Usuario string
}

func (w *WhatsApp) Enviar(mensaje string) {
	fmt.Printf("Enviando WhatsApp a %s: %s\n", w.Usuario, mensaje)
}

// Factory
func NuevaComunicacion(tipo, destino string) Comunicacion {
	switch tipo {
	case "email":
		return &Email{Direccion: destino}
	case "sms":
		return &SMS{Numero: destino}
	case "whatsapp":
		return &WhatsApp{Usuario: destino}
	default:
		return nil
	}
}

func main() {
	// Elegimos el tipo de comunicación en base a una flag
	flag := "sms"
	destino := "123456789"

	comunicador := NuevaComunicacion(flag, destino)
	if comunicador != nil {
		comunicador.Enviar("¡Hola desde Go!")
	} else {
		fmt.Println("Tipo de comunicación no soportado")
	}
}
