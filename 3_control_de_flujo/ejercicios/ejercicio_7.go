package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	//Escribe un programa donde se use switch para imprimir el nombre de la semana en ingles
	//Que el usuario lo escriba en español y lo imprimas en ingles.
	var dia string
	// Un solo lector por líneas: una línea vacía no termina el programa.
	lector := bufio.NewScanner(os.Stdin)
	fmt.Println("Escribe 'salir' para salir")

	for dia != "salir" {

		fmt.Println("Ingresa el dia de la semana en español")
		// Scan() es false solo con EOF: sin esto habría bucle infinito (#3).
		if !lector.Scan() {
			break
		}
		dia = strings.TrimSpace(lector.Text())
		if dia == "" {
			fmt.Println("No escribiste nada, intenta de nuevo")
			continue
		}

		switch dia {
		case "salir":
			// Salida explícita: sin mensaje de día inválido; el for termina.
		case "lunes", "Lunes", "LUNES":
			fmt.Println("Monday")
		case "martes", "Martes", "MARTES":
			fmt.Println("Tuesday")
		case "miercoles", "Miercoles", "MIERCOLES":
			fmt.Println("Wednesday")
		case "jueves", "Jueves", "JUEVES":
			fmt.Println("Thursday")
		case "viernes", "Viernes", "VIERNES":
			fmt.Println("Friday")
		case "sabado", "Sabado", "SABADO":
			fmt.Println("Saturday")
		case "domingo", "Domingo", "DOMINGO":
			fmt.Println("Sunday")
		default:
			fmt.Println("No es un dia de la semana")
		}
	}

}
