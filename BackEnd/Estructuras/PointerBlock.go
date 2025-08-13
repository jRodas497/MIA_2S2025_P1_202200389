package Estructuras

import (
	"encoding/binary"
	"fmt"
	"os"
)

// Estructura para almacenar bloques de punteros
type BloqueApuntador struct {
	B_apuntadores [16]int64
	// Punteros a bloques de carpetas o datos
}

// Localiza el primer puntero disponible y devuelve su indice
func (ba *BloqueApuntador) BuscarApuntadorLibre() (int, error) {
	// -1 o 0 indican punteros no asignados
	for i, puntero := range ba.B_apuntadores {
		if puntero == -1 || puntero == 0 { 
			return i, nil
		}
	}
	return -1, fmt.Errorf("no hay punteros disponibles en el bloque de apuntadores")
}

// Codificar serializa el BloqueApuntador en el archivo en la posicion especificada
func (ba *BloqueApuntador) Codificar(archivo *os.File, desplazamiento int64) error {
	_, err := archivo.Seek(desplazamiento, 0)
	if err != nil {
		return fmt.Errorf("error posicionando en el archivo: %w", err)
	}

	// Escribir estructura BloqueApuntador en el archivo
	err = binary.Write(archivo, binary.BigEndian, ba)
	if err != nil {
		return fmt.Errorf("error escribiendo el BloqueApuntador: %w", err)
	}
	return nil
}

// Decodificar deserializa el BloqueApuntador desde el archivo en la posicion especificada
func (ba *BloqueApuntador) Decodificar(archivo *os.File, desplazamiento int64) error {
	_, err := archivo.Seek(desplazamiento, 0)
	if err != nil {
		return fmt.Errorf("error posicionando en el archivo: %w", err)
	}

	// Leer estructura BloqueApuntador desde el archivo
	err = binary.Read(archivo, binary.BigEndian, ba)
	if err != nil {
		return fmt.Errorf("error leyendo el BloqueApuntador: %w", err)
	}
	return nil
}

