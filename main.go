package main

import (
	"fmt"
	"time"
)

func main() {
	// Prueba del comando mkdisk
	/*tokens := []string{"-size=10", "-unit=M", "-fit=FF", "-path=/tmp/test.mia"}

	  resultado, err := disk.ParserMkdisk(tokens)
	  if err != nil {
	      fmt.Printf("Error: %v\n", err)
	      return
	  }

	  fmt.Println(resultado)*/
	hola_mundo()
}
func hola_mundo() {
	fmt.Println("\n====================================================")
	fmt.Println("=== HOLA MUNDO - MIA PROJECT ===")
	fmt.Println("Bienvenido al proyecto MIA - GoDisk")
	fmt.Println("Proyecto 1 - Segundo Semestre 2025")
	fmt.Println("====================================================\n")

	fmt.Printf("Fecha y hora actual: %s\n", time.Now().Format("2006-01-02 15:04:05"))

	fmt.Println("\n====================================================")
	fmt.Println("Estructura del proyecto:")
	fmt.Println("- BackEnd/Comandos/Disk/ (comandos de disco)")
	fmt.Println("- BackEnd/Estructuras/ (estructuras de datos)")
	fmt.Println("- BackEnd/Utils/ (utilidades)")
	fmt.Println("====================================================")
}
func leerComandos() {
	fmt.Println("\nIngrese un comando o palabra (escriba 'salir' para terminar):")
	for {
		fmt.Print("> ")
		var input string
		fmt.Scanln(&input)
		if input == "salir" {
			fmt.Println("Saliendo del programa...")
			break
		}
		fmt.Printf("Usted escribió: %s\n", input)
		// Aquí puedes agregar la lógica para analizar el comando como en Analizador.go
	}
}

func init() {
	leerComandos()
}