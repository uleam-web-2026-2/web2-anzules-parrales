package transporte

import "bitfamily-api/internal/tareas"

type TareaPeticion struct {
	CategoriaID uint   `json:"categoria_id"`
	Descripcion string `json:"descripcion"`
	Recompensa  int    `json:"recompensa"`
}

func (p TareaPeticion) aEntidad() tareas.Tarea {
	return tareas.Tarea{
		CategoriaID: p.CategoriaID,
		Descripcion: p.Descripcion,
		Recompensa:  p.Recompensa,
	}
}

type TareaRespuesta struct {
	ID             uint   `json:"id"`
	CategoriaID    uint   `json:"categoria_id"`
	Dueno          string `json:"dueno,omitempty"`
	Descripcion    string `json:"descripcion"`
	Recompensa     int    `json:"recompensa"`
	Estado         string `json:"estado"`
	MedioPago      string `json:"medio_pago,omitempty"`
	EstadoPago     string `json:"estado_pago,omitempty"`
	ReferenciaPago string `json:"referencia_pago,omitempty"`
}

func nuevaRespuesta(t tareas.Tarea) TareaRespuesta {
	return TareaRespuesta{
		ID:             t.ID,
		CategoriaID:    t.CategoriaID,
		Dueno:          t.Dueno,
		Descripcion:    t.Descripcion,
		Recompensa:     t.Recompensa,
		Estado:         t.Estado,
		MedioPago:      t.MedioPago,
		EstadoPago:     t.EstadoPago,
		ReferenciaPago: t.ReferenciaPago,
	}
}
