package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	//Crea un programa que si eres mayor de edad,
	//te diga "Eres mayor de edad" y sino eres mayor de edad , te diga "Eres menor de edad"
	// Un solo lector por líneas: cada Enter es una línea completa, así un
	// error de lectura nunca se come el valor siguiente.
	lector := bufio.NewScanner(os.Stdin)

	fmt.Print("Para salir del programa presiona el 0\n\n")

	/*
	for{
		fmt.Println("Escribe tu edad: ")
		fmt.Scanf("%d", &edad)

		if edad >= 18 {
			fmt.Print("Eres mayor de edad\n\n")
		} else {
			fmt.Print("Eres menor de edad\n\n")
		}
		if edad == 0 {
			break
		}
	}
	 */

	// si tu edad es igual a 17, "si me das dinero eres mayor de edad"
	for{
		fmt.Println("Escribe tu edad: ")
		// Scan() es false solo con EOF (o error de lectura): ahí termina.
		if !lector.Scan() {
			break
		}
		texto := strings.TrimSpace(lector.Text())
		if texto == "" {
			fmt.Println("No escribiste nada, intenta de nuevo")
			continue
		}
		// ParseUint con 8 bits rechaza texto, negativos y valores mayores a 255.
		numero, err := strconv.ParseUint(texto, 10, 8)
		if err != nil {
			fmt.Println("Escribe un número entre 0 y 255")
			continue
		}
		edad := uint8(numero)

		if edad >= 18 {
			fmt.Print("Eres mayor de edad\n\n")
		}else if edad == 17 {
			fmt.Print("Si me das dinero eres mayor de edad\n\n")
		} else {
			fmt.Print("Eres menor de edad\n\n")
		}

		if edad == 0 {
			break
		}
	}

}
