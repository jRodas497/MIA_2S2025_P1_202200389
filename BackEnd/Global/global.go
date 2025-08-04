package global

import (
	"fmt"
	"errors"
	"os"
	
	estructuras "backend/estructuras"
)

const full_carnet = "202200389"
const carnet = "89"

func global() {
	fmt.Println("GLOBAL!")
	fmt.Println("Bienvenido al GLOBAL - GoDisk")
	fmt.Println("====================================================")
}
