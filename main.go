
package main

import "fmt"

func main() {
	fmt.Println("Hola Go 👋")

	// Variables
	nombre := "Frans"
	edad := 20
	fmt.Println("Nombre:", nombre)
	fmt.Println("Edad:", edad)

	// Condicional
	if edad >= 18 {
		fmt.Println("Sos mayor de edad")
	} else {
		fmt.Println("Sos menor de edad")
	}

	// Bucle
	for i := 1; i <= 5; i++ {
		fmt.Println("Número:", i)
	}

	// Función
	saludo(nombre)
}
// Función simple
func saludo(nombre string) {
	fmt.Println("Bienvenido,", nombre)
}
