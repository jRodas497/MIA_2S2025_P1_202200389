package estructuras

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	utils "MIA/BackEnd/utils"
)

/*
Estructura principal del Master Boot Record
Contiene metadatos del disco y tabla de particiones primarias/extendidas
*/
type MBR struct {
	MbrSize          int32        // Capacidad total del disco en bytes
	MbrCreacionDate  float32      // Timestamp de creación del disco
	MbrDiskSignature int32        // Identificador único del disco (generado aleatoriamente)
	MbrDiskFit       [1]byte      // Algoritmo de asignación: BF, FF, WF
	MbrPartitions    [4]Particion // Tabla de particiones (máximo 4 entradas)
}

// Codificar serializa la estructura MBR hacia el archivo
func (mbr *MBR) Codificar(archivo *os.File) error {
	return utils.EscribirAArchivo(archivo, 0, mbr) // Persistir MBR al inicio del archivo
}

// Decodificar reconstruye la estructura MBR desde el archivo
func (mbr *MBR) Decodificar(archivo *os.File) error {
	return utils.LeerDeArchivo(archivo, 0, mbr) // Leer MBR desde el inicio del archivo
}

/*
Localiza la primera partición disponible en la tabla
Retorna: puntero a partición, offset calculado, índice en tabla
*/
func (mbr *MBR) ObtenerPrimeraParticionDisponible() (*Particion, int, int) {
	// Calcular desplazamiento inicial considerando el MBR
	desplazamiento := binary.Size(mbr) // Dimensión del MBR en bytes

	// Explorar tabla de particiones
	for i := 0; i < len(mbr.MbrPartitions); i++ {
		if mbr.MbrPartitions[i].Part_start == -1 { // Entrada libre encontrada
			return &mbr.MbrPartitions[i], desplazamiento, i
		} else {
			// Avanzar el desplazamiento sumando la dimensión de la partición actual
			desplazamiento += int(mbr.MbrPartitions[i].Part_size)
		}
	}
	return nil, -1, -1 // No hay particiones disponibles
}

/*
Busca una partición específica por su identificador
Parámetro: nombre de la partición a localizar
*/
func (mbr *MBR) ObtenerParticionPorNombre(nombre string) (*Particion, int) {
	for i, particion := range mbr.MbrPartitions {
		nombreParticion := strings.Trim(string(particion.Part_name[:]), "\x00 ")
		nombreEntrada := strings.Trim(nombre, "\x00 ")

		// Comparación insensible a mayúsculas/minúsculas
		if strings.EqualFold(nombreParticion, nombreEntrada) {
			return &particion, i
		}
	}
	return nil, -1 // Partición no localizada
}

// Localiza partición mediante su identificador único
func (mbr *MBR) ObtenerParticionPorID(id string) (*Particion, error) {
	for i := 0; i < len(mbr.MbrPartitions); i++ {
		idParticion := strings.Trim(string(mbr.MbrPartitions[i].Part_id[:]), "\x00 ")
		idEntrada := strings.Trim(id, "\x00 ")

		// Verificar coincidencia de identificadores
		if strings.EqualFold(idParticion, idEntrada) {
			return &mbr.MbrPartitions[i], nil
		}
	}
	return nil, errors.New("partición con ID especificado no encontrada")
}

// VerificarParticionExtendida examina si existe una partición extendida activa
func (mbr *MBR) VerificarParticionExtendida() bool {
	for _, particion := range mbr.MbrPartitions {
		// Examinar tipo de partición
		if particion.Part_type[0] == 'E' {
			return true // Partición extendida detectada
		}
	}
	return false // No se encontró partición extendida
}

/*
Calcula el espacio libre restante en el disco
Considera el MBR y todas las particiones asignadas
*/
func (mbr *MBR) CalcularEspacioDisponible() (int32, error) {
	capacidadTotal := mbr.MbrSize
	espacioUsado := int32(binary.Size(MBR{})) // Dimensión del MBR

	particiones := mbr.MbrPartitions[:] // Obtener todas las entradas
	for _, part := range particiones {
		if part.Part_size != 0 { // Partición activa/ocupada
			espacioUsado += part.Part_size
		}
	}

	if espacioUsado >= capacidadTotal {
		return 0, fmt.Errorf("no hay espacio disponible en el disco")
	}

	return capacidadTotal - espacioUsado, nil
}

// Imprimir despliega la información principal del MBR
func (mbr *MBR) Imprimir() {
	tiempoCreacion := time.Unix(int64(mbr.MbrCreacionDate), 0)
	algoritmoAjuste := rune(mbr.MbrDiskFit[0])

	fmt.Printf("═══ MASTER BOOT RECORD ═══\n")
	fmt.Printf("Capacidad: %d bytes | Creado: %s\n",
		mbr.MbrSize, tiempoCreacion.Format("2006-01-02 15:04:05"))
	fmt.Printf("Firma: %d | Ajuste: %c\n",
		mbr.MbrDiskSignature, algoritmoAjuste)
	fmt.Printf("═══════════════════════════\n")
}

// ImprimirParticiones muestra el estado detallado de la tabla de particiones
func (mbr *MBR) ImprimirParticiones() {
	fmt.Printf("\n TABLA DE PARTICIONES\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	for i, particion := range mbr.MbrPartitions {
		estadoParticion := rune(particion.Part_status[0])
		tipoParticion := rune(particion.Part_type[0])
		ajusteParticion := rune(particion.Part_fit[0])
		nombreParticion := strings.TrimSpace(string(particion.Part_name[:]))
		idParticion := strings.TrimSpace(string(particion.Part_id[:]))

		// Mostrar información condensada por línea
		fmt.Printf("│ Slot %d │ Estado:%c │ Tipo:%c │ Ajuste:%c │ Inicio:%d │ Dimensión:%d │ Nombre:%s │ Correlativo:%d │ ID:%s │\n",
			i+1, estadoParticion, tipoParticion, ajusteParticion,
			particion.Part_start, particion.Part_size, nombreParticion,
			particion.Part_correlative, idParticion)
	}
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
}
