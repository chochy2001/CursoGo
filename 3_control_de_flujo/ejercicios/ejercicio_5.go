package main

import "fmt"

func main() {
	//Crea un programa que si eres mayor de edad,
	//te diga "Eres mayor de edad" y sino eres mayor de edad , te diga "Eres menor de edad"
	var edad uint8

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
		fmt.Scanf("%d", &edad)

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
