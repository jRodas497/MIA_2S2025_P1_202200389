package estructuras

import (
	"fmt"
	"os"

	utils "backend/utils"
)

/*  Representa un bloque de carpeta de 4 contenidos  */
type FolderBlock struct {
	/*  Total: 64 bytes  */
	B_cont [4]FolderContent // 4 * 16 = 64 bytes
}

/*  Representa el contenido dentro de un bloque de carpeta  */
type FolderContent struct {
	/*  Total: 16 bytes  */
	B_name  [12]byte
	B_inodo int32
}

/*  Serializa la estructura FolderBlock en un archivo binario en la posicion especificada  */
func (bc *FolderBlock) Codificar(archivo *os.File, desplazamiento int64) error {
	err := utils.EscribirAArchivo(archivo, desplazamiento, bc)
	if err != nil {
		return fmt.Errorf("error escribiendo FolderBlock al archivo: %w", err)
	}
	return nil
}

/*  Decodificar deserializa la estructura FolderBlock desde un archivo binario en la posicion especificada  */
func (bc *FolderBlock) Decodificar(archivo *os.File, desplazamiento int64) error {
	err := utils.LeerDeArchivo(archivo, desplazamiento, bc)
	if err != nil {
		return fmt.Errorf("error leyendo FolderBlock desde archivo: %w", err)
	}
	return nil
}

/*  Imprimir muestra los atributos del bloque de carpeta  */
func (bc *FolderBlock) Imprimir() {
	for i, contenido := range bc.B_cont {
		nombre := string(contenido.B_name[:])
		fmt.Printf("Contenido %d:\n", i+1)
		fmt.Printf("  Nombre: %s\n", nombre)
		fmt.Printf("  Inodo: %d\n", contenido.B_inodo)
	}
}
