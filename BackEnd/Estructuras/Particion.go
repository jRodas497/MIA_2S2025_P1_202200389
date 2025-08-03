package estructuras

import "fmt"

// Estructura que representa una particion
type Particion struct {
	Part_status      [1]byte  // indica si la partición está activa (1) o inactiva (0)
	Part_type        [1]byte  // P para primaria, E para extendida
	Part_fit         [1]byte  // BF para Best Fit, FF para First Fit, WF para Worst Fit
	Part_start       int32    // posición inicial de la partición en bytes
	Part_size        int32    // tamaño de la partición en bytes
	Part_name        [16]byte // nombre asignado a la partición
	Part_correlative int32    // número correlativo, se asigna al montar la partición
	Part_id          [4]byte  // identificador único, se asigna al montar la partición
	// Estructura de 32 bytes en total
}

// Metodo que crea una particion
func (p *Particion) CrearParticion(inicioParticion, capacidadParticion int, tipoParticion, ajusteParticion, nombreParticion string) {
	// Asignamos el valor status de la particion
	p.Part_status[0] = '0' // 0 = Inactiva, 1 = Activa
	p.Part_start = int32(inicioParticion)
	p.Part_size = int32(capacidadParticion)

	if len(tipoParticion) > 0 {
		p.Part_type[0] = tipoParticion[0]
	}

	if len(ajusteParticion) > 0 {
		p.Part_fit[0] = ajusteParticion[0]
	}

	copy(p.Part_name[:], nombreParticion)
}

// Metodo que monta una particion
func (p *Particion) MontarParticion(correlativo int, id string) error {
	p.Part_correlative = int32(correlativo)
	copy(p.Part_id[:], id)
	return nil
}

// Imprimir los valores de la partición en una sola línea
func (p *Particion) Imprimir() {
	fmt.Printf("Estado: %c | Tipo: %c | Ajuste: %c | Inicio: %d | Capacidad: %d | Nombre: %s | Correlativo: %d | ID: %s\n",
		p.Part_status[0], p.Part_type[0], p.Part_fit[0], p.Part_start, p.Part_size,
		string(p.Part_name[:]), p.Part_correlative, string(p.Part_id[:]))
}

/*
func (p *Particion) ObtenerEstado() byte {
	return p.Part_status[0]
}

func (p *Particion) ObtenerTipo() byte {
	return p.Part_type[0]
}

func (p *Particion) ObtenerAjuste() byte {
	return p.Part_fit[0]
}

func (p *Particion) ObtenerInicio() int32 {
	return p.Part_start
}

func (p *Particion) ObtenerCapacidad() int32 {
	return p.Part_size
}

func (p *Particion) ObtenerNombre() string {
	return string(p.Part_name[:])
}

func (p *Particion) ObtenerCorrelativo() int32 {
	return p.Part_correlative
}

func (p *Particion) ObtenerID() string {
	return string(p.Part_id[:])
}

func (p *Particion) EstaVacia() bool {
	return p.Part_status[0] == '0' && p.Part_start == -1 && p.Part_size == -1
}

func (p *Particion) ActivarParticion() {
	p.Part_status[0] = '1'
}

func (p *Particion) DesactivarParticion() {
	p.Part_status[0] = '0'
}
*/
