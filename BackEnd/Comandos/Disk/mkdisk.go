package disk

/*utils "backend/Utils"
structures "backend/Estructuras"*/

// Constantes  unit/fit
const (
	UnitK = "K"
	UnitM = "M"
	FitBF = "BF"
	FitFF = "FF"
	FitWF = "WF"
)

type MkDisk struct {
	/* Tamaño */
	size int
	/* Dimensional (K o M) */
	unit string
	/* Ajuste (BF, FF, WF) */
	fit string
	/* Ruta del disco */
	path string
}
