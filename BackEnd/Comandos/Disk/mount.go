package Disk

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	Estructuras "backend/Estructuras"
	Global "backend/Global"
	Utils "backend/Utils"
)

type Mount struct {
	ruta   string
	nombre string
}

// Comando mount, devuelve una instancia de MOUNT junto con buffer de salida
func AnalizarMount(tokens []string) (string, error) {
	var bufferSalida bytes.Buffer
	cmd := &Mount{}

	argumentos := strings.Join(tokens, " ")
	re := regexp.MustCompile(`-path="[^"]+"|-path=[^\s]+|-name="[^"]+"|-name=[^\s]+`)
	coincidencias := re.FindAllString(argumentos, -1)

	for _, coincidencia := range coincidencias {
		clavValor := strings.SplitN(coincidencia, "=", 2)
		if len(clavValor) != 2 {
			return "", fmt.Errorf("formato de parametro invalido: %s", coincidencia)
		}
		clave, valor := strings.ToLower(clavValor[0]), clavValor[1]
		if strings.HasPrefix(valor, "\"") && strings.HasSuffix(valor, "\"") {
			valor = strings.Trim(valor, "\"")
		}

		// Parametros
		switch clave {
		case "-path":
			if valor == "" {
				return "", errors.New("la ruta no puede estar vacia")
			}
			cmd.ruta = valor
		case "-name":
			if valor == "" {
				return "", errors.New("el nombre no puede estar vacio")
			}
			cmd.nombre = valor
		default:
			return "", fmt.Errorf("parametro desconocido: %s", clave)
		}
	}

	if cmd.ruta == "" {
		return "", errors.New("faltan parametros requeridos: -path")
	}
	if cmd.nombre == "" {
		return "", errors.New("faltan parametros requeridos: -name")
	}

	// Comando mount | Capturar los mensajes importantes en el buffer
	err := comandoMount(cmd, &bufferSalida)
	if err != nil {
		fmt.Println("Error:", err)
		return "", err
	}

	// Retornar los mensajes importantes al frontend
	return bufferSalida.String(), nil
}

func comandoMount(mount *Mount, bufferSalida *bytes.Buffer) error {
	fmt.Fprintln(bufferSalida, "========================== MOUNT ==========================")

	// Verificar la existencia del archivo
	archivo, err := os.OpenFile(mount.ruta, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error abriendo el archivo del disco en la ruta: %s: %v", mount.ruta, err)
	}
	defer archivo.Close()

	// Leer el MBR del disco
	var mbr Estructuras.MBR
	err = mbr.Decodificar(archivo)
	if err != nil {
		return fmt.Errorf("error deserializando el MBR: %v", err)
	}

	// Buscar la particion con el nombre especificado
	particion, indiceParticion := mbr.ObtenerParticionPorNombre(mount.nombre)
	if particion == nil {
		return fmt.Errorf("error: la particion '%s' no existe en el disco", mount.nombre)
	}

	// Verificar si la particion ya esta montada
	for id, rutaMontada := range Global.ParticionesMontadas {
		if rutaMontada == mount.ruta && strings.Contains(id, mount.nombre) {
			return fmt.Errorf("error: la particion '%s' ya esta montada con ID: %s", mount.nombre, id)
		}
	}

	// ID para la particion
	idParticion, err := GenerarIdParticion(mount, indiceParticion)
	if err != nil {
		return fmt.Errorf("error generando el ID de la particion: %v", err)
	}

	// Particion montada en lista de particiones montadas globales
	Global.ParticionesMontadas[idParticion] = mount.ruta

	// Actualizar la particion como montada en el MBR
	particion.MontarParticion(indiceParticion, idParticion)
	mbr.MbrPartitions[indiceParticion] = *particion

	// Guardar los cambios en el MBR de vuelta en el disco
	err = mbr.Codificar(archivo)
	if err != nil {
		return fmt.Errorf("error serializando el MBR de vuelta al disco: %v", err)
	}

	// Mostrar el estado de las particiones montadas
	fmt.Fprintf(bufferSalida, "Particion '%s' con ID: %s\n", mount.nombre, idParticion)
	fmt.Fprintln(bufferSalida, "\n Particiones Montadas: ")
	for id, ruta := range Global.ParticionesMontadas {
		fmt.Fprintf(bufferSalida, "ID: %s | Ruta: %s\n", id, ruta)
	}
	fmt.Fprintln(bufferSalida, "===========================================================")

	return nil
}

// Genera un ID unico para la particion montada
func GenerarIdParticion(mount *Mount, indiceParticion int) (string, error) {
	ultimosDos := Global.Carnet[len(Global.Carnet)-2:]
	letra, err := Utils.ObtenerLetra(mount.ruta)
	if err != nil {
		return "", err
	}

	idParticion := fmt.Sprintf("%s%d%s", ultimosDos, indiceParticion+1, letra)
	return idParticion, nil
}
