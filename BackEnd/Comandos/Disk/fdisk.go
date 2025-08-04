package disk

import (
	estructuras "backend/estructuras"
	utils "backend/utils"
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// FDisk representa el comando fdisk con sus parametros
type FDisk struct {
	capacidad int    // Dimension de la particion
	unidad    string // Unidad de medida del dimension (K o M)
	ajuste    string // Tipo de ajuste (BF, FF, WF)
	ruta      string // Ubicacion del archivo del disco
	tipo      string // Categoria de particion (P, E, L)
	nombre    string // Identificador de la particion
}

// AnalizadorFdisk procesa el comando fdisk y retorna los mensajes generados
func ParserFdisk(tokens []string) (string, error) {
	var bufferSalida bytes.Buffer
	cmd := &FDisk{}

	argumentos := strings.Join(tokens, " ")
	patron := regexp.MustCompile(`-size=\d+|-unit=[bBkKmM]|-fit=[bBfFwfW]{2}|-path="[^"]+"|-path=[^\s]+|-type=[pPeElL]|-name="[^"]+"|-name=[^\s]+`)
	coincidencias := patron.FindAllString(argumentos, -1)

	for _, coincidencia := range coincidencias {
		claveValor := strings.SplitN(coincidencia, "=", 2)
		if len(claveValor) != 2 {
			return "", fmt.Errorf("formato de parametro invalido: %s", coincidencia)
		}
		clave, valor := strings.ToLower(claveValor[0]), claveValor[1]
		if strings.HasPrefix(valor, "\"") && strings.HasSuffix(valor, "\"") {
			valor = strings.Trim(valor, "\"")
		}

		switch clave {
		case "-size":
			dimension, err := strconv.Atoi(valor)
			if err != nil || dimension <= 0 {
				return "", errors.New("la dimension debe ser un numero entero positivo")
			}
			cmd.capacidad = dimension
		case "-unit":
			valor = strings.ToUpper(valor)
			if valor != "B" && valor != "K" && valor != "M" {
				return "", errors.New("la unidad debe ser B, K, M")
			}
			cmd.unidad = valor
		case "-fit":
			valor = strings.ToUpper(valor)
			if valor != "BF" && valor != "FF" && valor != "WF" {
				return "", errors.New("el ajuste debe ser BF, FF, WF")
			}
			cmd.ajuste = valor
		case "-path":
			if valor == "" {
				return "", errors.New("la ruta no puede estar vacia")
			}
			cmd.ruta = valor
		case "-type":
			valor = strings.ToUpper(valor)
			if valor != "P" && valor != "E" && valor != "L" {
				return "", errors.New("el tipo debe ser P, E, L")
			}
			cmd.tipo = valor
		case "-name":
			if valor == "" {
				return "", errors.New("el nombre no puede estar vacio")
			}
			cmd.nombre = valor
		default:
			return "", fmt.Errorf("parametro desconocido: %s", clave)
		}
	}

	// Verificar parametros obligatorios
	if cmd.capacidad == 0 {
		return "", errors.New("faltan parametros requeridos: -size")
	}
	if cmd.ruta == "" {
		return "", errors.New("faltan parametros requeridos: -path")
	}
	if cmd.nombre == "" {
		return "", errors.New("faltan parametros requeridos: -name")
	}

	// Asignar valores predeterminados
	if cmd.unidad == "" {
		cmd.unidad = "K"
	}
	if cmd.ajuste == "" {
		cmd.ajuste = "WF"
	}
	if cmd.tipo == "" {
		cmd.tipo = "P"
	}

	// Ejecutar operacion fdisk y capturar mensajes en el buffer
	err := ejecutarComandoFdisk(cmd, &bufferSalida)
	if err != nil {
		return "", fmt.Errorf("error al crear la particion: %v", err)
	}

	return bufferSalida.String(), nil
}

func ejecutarComandoFdisk(fdisk *FDisk, bufferSalida *bytes.Buffer) error {
	fmt.Fprintf(bufferSalida, "---------------------------- FDisk ----------------------------\n")
	fmt.Fprintf(bufferSalida, "Generando particion '%s' con dimension %d %s\n",
		fdisk.nombre, fdisk.capacidad, fdisk.unidad)

	fmt.Printf("Detalles internos: dimension=%d, unidad=%s, ajuste=%s, ubicacion=%s, categoria=%s, nombre=%s\n",
		fdisk.capacidad, fdisk.unidad, fdisk.ajuste, fdisk.ruta, fdisk.tipo, fdisk.nombre)

	// Acceder al archivo del disco
	archivo, err := os.OpenFile(fdisk.ruta, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error accediendo al archivo del disco: %v", err)
	}
	defer archivo.Close()

	bytesCapacidad, err := utils.ConvertirABytes(fdisk.capacidad, fdisk.unidad)
	if err != nil {
		fmt.Println("Error convirtiendo dimension:", err)
		return err
	}

	switch fdisk.tipo {

	case "P":
		err = crearParticionPrimaria(archivo, fdisk, bytesCapacidad, bufferSalida)
		if err != nil {
			fmt.Println("Error generando particion primaria:", err)
			return err
		}
	case "E":
		fmt.Println("Generando particion extendida...")
		err = crearParticionExtendida(archivo, fdisk, bytesCapacidad, bufferSalida)
		if err != nil {
			fmt.Println("Error generando particion extendida:", err)
			return err
		}
	case "L":
		fmt.Println("Generando particion logica...")
		err = crearParticionLogica(archivo, fdisk, bytesCapacidad, bufferSalida)
		if err != nil {
			fmt.Println("Error generando particion logica:", err)
			return err
		}
	}

	fmt.Fprintln(bufferSalida, "Particion generada correctamente.")
	fmt.Fprintln(bufferSalida, "--------------------------------------------")
	return nil
}

// Generar una particion primaria
func crearParticionPrimaria(archivo *os.File, fdisk *FDisk, bytesCapacidad int, bufferSalida *bytes.Buffer) error {
	fmt.Fprintf(bufferSalida, "Construyendo particion primaria con dimension %d %s\n", fdisk.capacidad, fdisk.unidad)

	var mbr estructuras.MBR
	err := mbr.Decodificar(archivo)
	if err != nil {
		fmt.Println("Error deserializando el MBR:", err)
		return err
	}

	particionDisponible, inicioParticion, indiceParticion := mbr.ObtenerPrimeraParticionDisponible()
	if particionDisponible == nil {
		return errors.New("no hay espacio disponible en el MBR para una nueva particion")
	}

	espacioDisponible, err := mbr.CalcularEspacioDisponible()
	if err != nil {
		return err
	}

	if int32(bytesCapacidad) > espacioDisponible {
		return errors.New("no hay suficiente espacio para la particion primaria")
	}

	// Construccion de la particion primaria
	particionDisponible.CrearParticion(inicioParticion, bytesCapacidad, fdisk.tipo, fdisk.ajuste, fdisk.nombre)
	mbr.MbrPartitions[indiceParticion] = *particionDisponible

	err = mbr.Codificar(archivo)
	if err != nil {
		fmt.Println("Error actualizando MBR en disco:", err)
		return err
	}

	fmt.Fprintln(bufferSalida, "Particion primaria construida")
	return nil
}

// Generar una particion extendida
func crearParticionExtendida(archivo *os.File, fdisk *FDisk, bytesCapacidad int, bufferSalida *bytes.Buffer) error {
	fmt.Fprintf(bufferSalida, "Construyendo particion extendida con dimension %d %s\n", fdisk.capacidad, fdisk.unidad)
	var mbr estructuras.MBR

	// Deserializar la estructura MBR desde el archivo
	err := mbr.Decodificar(archivo)
	if err != nil {
		return fmt.Errorf("error al deserializar el MBR: %v", err)
	}

	// Verificar si ya existe una particion extendida
	if mbr.VerificarParticionExtendida() {
		return errors.New("ya existe una particion extendida en este disco")
	}

	espacioDisponible, err := mbr.CalcularEspacioDisponible()
	if err != nil {
		return err
	}

	if int32(bytesCapacidad) > espacioDisponible {
		return errors.New("no hay suficiente espacio para la particion extendida")
	}

	particionDisponible, inicioParticion, indiceParticion := mbr.ObtenerPrimeraParticionDisponible()
	if particionDisponible == nil {
		return errors.New("no hay espacio disponible en el MBR para una nueva particion")
	}

	// Construir la particion extendida
	particionDisponible.CrearParticion(inicioParticion, bytesCapacidad, fdisk.tipo, fdisk.ajuste, fdisk.nombre)
	mbr.MbrPartitions[indiceParticion] = *particionDisponible

	// Generar el primer EBR dentro de la particion extendida
	err = estructuras.CrearYEscribirEBR(int32(inicioParticion), 0, fdisk.ajuste[0], fdisk.nombre, archivo)
	if err != nil {
		return fmt.Errorf("error al crear el primer EBR en la particion extendida: %v", err)
	}

	// Serializar el MBR actualizado en el archivo del disco
	err = mbr.Codificar(archivo)
	if err != nil {
		return fmt.Errorf("error al actualizar el MBR en el disco: %v", err)
	}

	fmt.Fprintln(bufferSalida, "Particion extendida construida correctamente.")
	return nil
}

// Generar una particion logica
func crearParticionLogica(archivo *os.File, fdisk *FDisk, bytesCapacidad int, bufferSalida *bytes.Buffer) error {
	fmt.Fprintf(bufferSalida, "Construyendo particion logica con dimension %d %s\n", fdisk.capacidad, fdisk.unidad)
	var mbr estructuras.MBR

	err := mbr.Decodificar(archivo)
	if err != nil {
		return fmt.Errorf("error al deserializar el MBR: %v", err)
	}

	// Verificar si existe una particion extendida
	var particionExtendida *estructuras.Particion
	for i := range mbr.MbrPartitions {
		if mbr.MbrPartitions[i].Part_type[0] == 'E' {
			particionExtendida = &mbr.MbrPartitions[i]
			break
		}
	}

	if particionExtendida == nil {
		return errors.New("no se encontro una particion extendida en el disco")
	}

	ultimoEBR, err := estructuras.BuscarUltimoEBR(particionExtendida.Part_start, archivo)
	if err != nil {
		return fmt.Errorf("error al buscar el ultimo EBR: %v", err)
	}

	// Verificar si es primer EBR
	if ultimoEBR.Ebr_size == 0 {
		fmt.Println("Detectado EBR inicial vacio, asignando dimension a la nueva particion logica.")
		ultimoEBR.Ebr_size = int32(bytesCapacidad)
		copy(ultimoEBR.Ebr_name[:], fdisk.nombre)

		err = ultimoEBR.Codificar(archivo, int64(ultimoEBR.Ebr_start))
		if err != nil {
			return fmt.Errorf("error al escribir el primer EBR con la nueva particion logica: %v", err)
		}

		fmt.Fprintln(bufferSalida, "Primera particion logica construida correctamente.")
		return nil
	}

	// Inicio del nuevo EBR
	nuevoInicioEBR, err := ultimoEBR.CalcularInicioSiguienteEBR(particionExtendida.Part_start, particionExtendida.Part_size)
	if err != nil {
		return fmt.Errorf("error calculando el inicio del nuevo EBR: %v", err)
	}

	dimensionDisponible := particionExtendida.Part_size - (nuevoInicioEBR - particionExtendida.Part_start)
	if dimensionDisponible < int32(bytesCapacidad) {
		return errors.New("no hay suficiente espacio en la particion extendida para una nueva particion logica")
	}

	// Construir el nuevo EBR
	nuevoEBR := estructuras.EBR{}
	nuevoEBR.EstablecerEBR(fdisk.ajuste[0], int32(bytesCapacidad), nuevoInicioEBR, -1, fdisk.nombre)

	// Escribir el nuevo EBR en el disco
	err = nuevoEBR.Codificar(archivo, int64(nuevoInicioEBR))
	if err != nil {
		return fmt.Errorf("error al escribir el nuevo EBR en el disco: %v", err)
	}

	// Actualizar el ultimo EBR para que apunte al nuevo
	ultimoEBR.EstablecerSiguienteEBR(nuevoInicioEBR)
	err = ultimoEBR.Codificar(archivo, int64(ultimoEBR.Ebr_start))
	if err != nil {
		return fmt.Errorf("error al actualizar el EBR anterior: %v", err)
	}

	fmt.Fprintln(bufferSalida, "Particion logica construida correctamente.")
	return nil
}
