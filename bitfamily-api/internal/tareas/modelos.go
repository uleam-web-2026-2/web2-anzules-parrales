package tareas

import "time"

type Categoria struct {
	ID     uint    `json:"id"`
	Nombre string  `json:"nombre"`
	Tareas []Tarea `json:"tareas,omitempty"`
}

const (
	MedioEfectivo = "efectivo"
	MedioDeUna    = "deuna"
	MedioTarjeta  = "tarjeta"

	PagoPorConfirmar = "por_confirmar"
	PagoPagado       = "pagado"
	PagoVencido      = "vencido"
	PagoAnulado      = "anulado"
)

// Fase 2: La entidad ya no tiene etiquetas json
type Tarea struct {
	ID               uint
	CategoriaID      uint
	Dueno            string
	Descripcion      string
	Recompensa       int
	Estado           string
	MedioPago        string
	EstadoPago       string
	ReferenciaPago   string
	ComprobantePago  string
	PagoCreadoEn     *time.Time
	PagoVenceEn      *time.Time
	PagoConfirmadoEn *time.Time
	PagoAnuladoEn    *time.Time
}

var EstadosValidos = map[string]bool{
	"pendiente": true, "en_progreso": true, "completada": true, "cancelada": true,
}
