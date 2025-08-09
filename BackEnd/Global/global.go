package Global

import (
	"errors"
	"os"

	Estructuras "backend/Estructuras"
)

// Carnet del estudiante
const CarnetCompleto string = "202200389"
const Carnet string = "89"

var (
	// Info del usuario logueado
	UsuarioActual       *Estructuras.Usuario = nil
	ParticionesMontadas map[string]string    = make(map[string]string)
)

// ObtenerSuperblockParticionMontada obtiene el SuperBlock de la particion montada con el id especificado
func ObtenerSuperblockParticionMontada(id string) (*Estructuras.SuperBlock, *Estructuras.Particion, string, error) {
	// Obtener la ruta de la particion montada
	ruta := ParticionesMontadas[id]
	if ruta == "" {
		return nil, nil, "", errors.New("la particion no esta montada")
	}

	// Acceder al archivo para leer el MBR
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil, nil, "", err
	}
	defer archivo.Close()

	// Crear una instancia de MBR
	var mbr Estructuras.MBR

	// Deserializar la estructura MBR desde un archivo binario
	err = mbr.Decodificar(archivo)
	if err != nil {
		return nil, nil, "", err
	}

	// Buscar la particion con el id especificado
	particion, err := mbr.ObtenerParticionPorID(id)
	if particion == nil {
		return nil, nil, "", err
	}

	// Crear una instancia de SuperBlock
	var sb Estructuras.SuperBlock

	// Deserializar la estructura SuperBlock desde un archivo binario
	err = sb.Decodificar(archivo, int64(particion.Part_start))
	if err != nil {
		return nil, nil, "", err
	}

	return &sb, particion, ruta, nil
}

// ObtenerParticionMontada obtiene la particion montada con el id especificado
func ObtenerParticionMontada(id string) (*Estructuras.Particion, string, error) {
	// Obtener la ruta de la particion montada
	ruta := ParticionesMontadas[id]
	if ruta == "" {
		return nil, "", errors.New("la particion no esta montada")
	}

	// Acceder al archivo para leer el MBR
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil, "", err
	}
	defer archivo.Close()

	// Crear una instancia de MBR
	var mbr Estructuras.MBR

	// Deserializar la estructura MBR desde un archivo binario
	err = mbr.Decodificar(archivo)
	if err != nil {
		return nil, "", err
	}

	// Buscar la particion con el id especificado
	particion, err := mbr.ObtenerParticionPorID(id)
	if particion == nil {
		return nil, "", err
	}

	return particion, ruta, nil
}

// ObtenerParticionMontadaReporte obtiene el MBR y el SuperBlock de la particion montada con el id especificado
func ObtenerParticionMontadaReporte(id string) (*Estructuras.MBR, *Estructuras.SuperBlock, string, error) {
	// Obtener la ruta de la particion montada
	ruta := ParticionesMontadas[id]
	if ruta == "" {
		return nil, nil, "", errors.New("la particion no esta montada")
	}

	// Acceder al archivo para leer el MBR
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil, nil, "", err
	}
	defer archivo.Close()

	// Crear una instancia de MBR
	var mbr Estructuras.MBR

	// Deserializar la estructura MBR desde el archivo
	err = mbr.Decodificar(archivo)
	if err != nil {
		return nil, nil, "", err
	}

	// Buscar la particion con el id especificado
	particion, err := mbr.ObtenerParticionPorID(id)
	if err != nil {
		return nil, nil, "", err
	}

	// Crear una instancia de SuperBlock
	var sb Estructuras.SuperBlock

	// Deserializar la estructura SuperBlock desde el archivo
	err = sb.Decodificar(archivo, int64(particion.Part_start))
	if err != nil {
		return nil, nil, "", err
	}

	return &mbr, &sb, ruta, nil
}

// VerificarSesionActiva verifica si hay un usuario logueado actualmente
func VerificarSesionActiva() bool {
	return UsuarioActual != nil && UsuarioActual.Estado
}

// CerrarSesion termina la sesion del usuario actual
func CerrarSesion() {
	if UsuarioActual != nil {
		UsuarioActual.Estado = false // Cambiar el estado del usuario a no logueado
		UsuarioActual = nil          // Limpiar la informacion del usuario
	}
}
