package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	//Escribe un programa en donde se use el switch sin ninguna condición.
	// Un solo lector por líneas: solo EOF o "0" + "salir" terminan el programa.
	lector := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Ingrese su edad: ")
		if !lector.Scan() {
			break // EOF
		}
		texto := strings.TrimSpace(lector.Text())
		if texto == "" {
			fmt.Println("No escribiste nada, intenta de nuevo")
			continue
		}
		numero, err := strconv.ParseUint(texto, 10, 8)
		if err != nil {
			fmt.Println("Escribe un número entre 0 y 255")
			continue
		}
		edad := uint8(numero)

		var nombre string
		for nombre == "" {
			fmt.Println("Ingresa tu nombre")
			if !lector.Scan() {
				return // EOF
			}
			nombre = strings.TrimSpace(lector.Text())
			if nombre == "" {
				fmt.Println("El nombre no puede estar vacío")
			}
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
