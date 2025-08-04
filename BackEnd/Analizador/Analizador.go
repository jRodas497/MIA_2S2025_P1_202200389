package analizador

import (
	// comandos "MIA/BackEnd/comandos"
	discos "backend/comandos/disk"
	// usuarios "MIA/BackEnd/comandos/usuarios"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Funcion principal que procesa las entradas del usuario
func Analizar(entrada string) (string, error) {
	// Detectar comentarios en la entrada
	if strings.HasPrefix(strings.TrimSpace(entrada), "#") {
		return fmt.Sprintf("Comentario procesado: %s", entrada), nil
	}

	// Dividir la entrada en tokens individuales
	tokens := strings.Fields(entrada)
	if len(tokens) == 0 {
		return "", errors.New("entrada vacia proporcionada")
	}

	// Buscar el comando en el mapa de funciones
	funcionComando, existe := mapaComandos[tokens[0]]
	if !existe {
		switch tokens[0] {

		case "clear":
			return limpiarTerminal()
		case "exit":
			os.Exit(0)
		}

		return "", fmt.Errorf("comando no reconocido: %s", tokens[0])
	}

	// Invocar la funcion asociada al comando
	return funcionComando(tokens[1:])
}

// Diccionario que asocia comandos con sus funciones correspondientes
var mapaComandos = map[string]func([]string) (string, error){
	"mkdisk": func(argumentos []string) (string, error) {
		resultado, err := discos.ParserMkdisk(argumentos)
		return fmt.Sprintf("%v", resultado), err
	},

	"rmdisk": func(argumentos []string) (string, error) {
		resultado, err := discos.ParserRmdisk(argumentos)
		return fmt.Sprintf("%v", resultado), err
	},
	/*
			   "fdisk": func(argumentos []string) (string, error) {
			       resultado, err := discos.ParserFdisk(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "mount": func(argumentos []string) (string, error) {
			       resultado, err := discos.ParserMount(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },

		// mounted  //

			   "mkfs": func(argumentos []string) (string, error) {
			       resultado, err := discos.ParserMkfs(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "rep": func(argumentos []string) (string, error) {
			       resultado, err := comandos.ParserRep(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "login": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserLogin(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "logout": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserLogout(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "mkgrp": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserMkgrp(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "rmgrp": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserRmgrp(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "mkusr": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserMkusr(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "rmusr": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserRmusr(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "chgrp": func(argumentos []string) (string, error) {
			       resultado, err := usuarios.ParserChgrp(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "mkfile": func(argumentos []string) (string, error) {
			       resultado, err := comandos.ParserMkfile(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "mkdir": func(argumentos []string) (string, error) {
			       resultado, err := comandos.ParserMkdir(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
			   "cat": func(argumentos []string) (string, error) {
			       resultado, err := comandos.ParserCat(argumentos)
			       return fmt.Sprintf("%v", resultado), err
			   },
	*/

	"help": mostrarAyuda,
}

// Muestra informacion de ayuda sobre comandos disponibles
func mostrarAyuda(argumentos []string) (string, error) {
	mensajeAyuda := `
Lista de comandos disponibles en el sistema:

GESTION DE DISCOS:
- mkdisk: Genera un nuevo disco virtual
  Sintaxis: mkdisk -size=100 -unit=M -fit=FF -path="/ruta/archivo.mia"

- rmdisk: Elimina un disco virtual existente
  Sintaxis: rmdisk -path="/ruta/archivo.mia"

- fdisk: Administra particiones en el disco
  Sintaxis: fdisk -size=50 -unit=M -path="/ruta/archivo.mia" -type=P -name="Particion1"

- mount: Monta una particion en el sistema
  Sintaxis: mount -path="/ruta/archivo.mia" -name="Particion1"

- mkfs: Aplica formato a una particion
  Sintaxis: mkfs -id=vd1 -type=full

ADMINISTRACION DE USUARIOS:
- login: Accede al sistema con credenciales
  Sintaxis: login -user=admin -pass=1234 -id=vd1

- logout: Termina la sesion actual
  Sintaxis: logout

- mkgrp: Registra un nuevo grupo
  Sintaxis: mkgrp -name=usuarios

- rmgrp: Remueve un grupo del sistema
  Sintaxis: rmgrp -name=usuarios

- mkusr: Crea una nueva cuenta de usuario
  Sintaxis: mkusr -user=usuario1 -pass=clave -grp=usuarios

- rmusr: Elimina una cuenta de usuario
  Sintaxis: rmusr -user=usuario1

- chgrp: Modifica el grupo de un usuario
  Sintaxis: chgrp -user=usuario1 -grp=usuarios

MANEJO DE ARCHIVOS:
- mkfile: Crea un nuevo archivo
  Sintaxis: mkfile [parametros]

- mkdir: Genera un directorio
  Sintaxis: mkdir [parametros]

- cat: Muestra el contenido de archivos
  Sintaxis: cat [parametros]

HERRAMIENTAS ADICIONALES:
- rep: Produce reportes del sistema
  Sintaxis: rep -id=vd1 -path="/ruta/archivo.mia" -name=mbr

- clear: Limpia la pantalla de la terminal

- exit: Finaliza la ejecucion del programa

- help: Presenta esta informacion de ayuda

`
	return mensajeAyuda, nil
}

// Limpia el contenido de la terminal segun el sistema operativo
func limpiarTerminal() (string, error) {
	var args []string
	var cmdName string

	if runtime.GOOS == "windows" {
		cmdName = "cmd"
		args = []string{"/c", "cls"}
	} else {
		cmdName = "clear"
		args = []string{}
	}

	cmd := exec.Command(cmdName, args...)
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("no se pudo limpiar la terminal: %v", err)
	}
	return "Terminal limpiada correctamente", nil
}
