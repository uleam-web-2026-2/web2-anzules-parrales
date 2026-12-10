package almacen

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"bitfamily-api/internal/almacen/filas"
	"bitfamily-api/internal/tareas"
)

type TareasSqlc struct {
	*Tareas
	Conexion *sql.DB
	q        *filas.Queries
}

var _ tareas.Repositorio = (*TareasSqlc)(nil)

func NuevoTareasSqlc(g *Tareas, c *sql.DB) *TareasSqlc {
	return &TareasSqlc{Tareas: g, Conexion: c, q: filas.New(c)}
}

func nullTimeAPuntero(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}

func punteroANullTime(pt *time.Time) sql.NullTime {
	if pt == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *pt, Valid: true}
}

func (a *TareasSqlc) Buscar(id uint) (tareas.Tarea, error) {
	f, err := a.q.BuscarTarea(context.Background(), int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return tareas.Tarea{}, tareas.ErrNoExiste
	}
	if err != nil {
		return tareas.Tarea{}, err
	}
	return tareas.Tarea{
		ID:               uint(f.ID),
		CategoriaID:      uint(f.CategoriaID),
		Dueno:            f.Dueno,
		Descripcion:      f.Descripcion,
		Recompensa:       int(f.Recompensa),
		Estado:           f.Estado,
		MedioPago:        f.MedioPago,
		EstadoPago:       f.EstadoPago,
		ReferenciaPago:   f.ReferenciaPago,
		ComprobantePago:  f.ComprobantePago,
		PagoCreadoEn:     nullTimeAPuntero(f.PagoCreadoEn),
		PagoVenceEn:      nullTimeAPuntero(f.PagoVenceEn),
		PagoConfirmadoEn: nullTimeAPuntero(f.PagoConfirmadoEn),
		PagoAnuladoEn:    nullTimeAPuntero(f.PagoAnuladoEn),
	}, nil
}

func (a *TareasSqlc) Guardar(t *tareas.Tarea) error {
	n, err := a.q.GuardarTarea(context.Background(), filas.GuardarTareaParams{
		ID:               int64(t.ID),
		CategoriaID:      int64(t.CategoriaID),
		Dueno:            t.Dueno,
		Descripcion:      t.Descripcion,
		Recompensa:       int64(t.Recompensa),
		Estado:           t.Estado,
		MedioPago:        t.MedioPago,
		EstadoPago:       t.EstadoPago,
		ReferenciaPago:   t.ReferenciaPago,
		ComprobantePago:  t.ComprobantePago,
		PagoCreadoEn:     punteroANullTime(t.PagoCreadoEn),
		PagoVenceEn:      punteroANullTime(t.PagoVenceEn),
		PagoConfirmadoEn: punteroANullTime(t.PagoConfirmadoEn),
		PagoAnuladoEn:    punteroANullTime(t.PagoAnuladoEn),
	})
	if err == nil && n == 0 {
		return tareas.ErrNoExiste
	}
	return err
}
