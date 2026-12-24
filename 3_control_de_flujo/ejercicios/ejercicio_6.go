package main

import (
	"errors"
	"fmt"
	"io"
)

func main() {
	//Escribe un programa en donde se use el switch sin ninguna condición.
	for {
		var edad uint8
		var nombre string
		fmt.Println("Ingrese su edad: ")
		if _, err := fmt.Scanf("%d", &edad); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			var resto string
			fmt.Scanf("%s", &resto) // descarta el token inválido (#3)
			continue
		}
		fmt.Println("Ingresa tu nombre")
		if _, err := fmt.Scanf("%s", &nombre); err != nil {
			break // EOF: terminar limpio en vez de clasificar ceros (#3)
		}

		// La salida se evalúa antes del switch: si no, el caso de Pedro
		// intercepta también el 0 "salir" (#3).
		if edad == 0 && nombre == "salir" {
			break
		}

		switch {
		case edad < 18 && nombre == "Juan":
			fmt.Println("Eres menor de edad Juan")
		case edad < 18 && nombre == "Pedro":
			fmt.Println("Eres menor de edad Pedro")
		case edad >= 18 && nombre == "Maria":
			fmt.Println("Eres mayor de edad Maria")
		case edad == 17 && nombre == "Jorge":
			fmt.Println("tu edad es igual a 17 y tu nombre es Jorge")
		case edad == 17:
			fmt.Println("tu edad es igual a 17")
		case nombre == "Jorge":
			fmt.Println("tu nombre es Jorge")
		default:
			fmt.Println("No se puede determinar")
		}

	}

}
