package estructuras

import "fmt"

// Group define la estructura para los grupos del sistema
type Group struct {
	GID   string //  Identificador unico del grupo, si es 0 esta eliminado
	Tipo  string //  Tipo de entidad, en este caso "G" para grupos
	Grupo string //  Nombre del grupo
}

//  NuevoGrupo crea un nuevo grupo
func NuevoGrupo(gid, grupo string) *Group {
	return &Group{gid, "G", grupo}
}

//  ToString devuelve una representacion en cadena del grupo
func (g *Group) ToString() string {
	return fmt.Sprintf("%s,%s,%s", g.GID, g.Tipo, g.Grupo)
}

//  Eliminar borra el grupo (cambia el GID a "0")
func (g *Group) Eliminar() {
	g.GID = "0"
}
