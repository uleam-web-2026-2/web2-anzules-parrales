package tareas

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

const (
	duracionEfectivo = 2 * time.Hour
	duracionDeUna    = 24 * time.Hour
)

type ReporteMedioPago struct {
	MedioPago      string         `json:"medio_pago"`
	TotalRegistros int            `json:"total_registros"`
	PorEstadoPago  map[string]int `json:"por_estado_pago"`
}

type Servicio struct {
	repo   Repositorio
	avisos Avisador
	ahora  func() time.Time
	seqRef atomic.Uint64
}

func NuevoServicio(repo Repositorio) *Servicio {
	return &Servicio{
		repo:  repo,
		ahora: time.Now,
	}
}

func (s *Servicio) ConReloj(fn func() time.Time) {
	if fn != nil {
		s.ahora = fn
	}
}

func (s *Servicio) AvisarCon(a Avisador) { s.avisos = a }

func (s *Servicio) Listar(estado string) ([]Tarea, error)  { return s.repo.Listar(estado) }
func (s *Servicio) Buscar(id uint) (Tarea, error)          { return s.repo.Buscar(id) }
func (s *Servicio) Borrar(id uint) error                   { return s.repo.Borrar(id) }
func (s *Servicio) ListarCategorias() ([]Categoria, error) { return s.repo.ListarCategorias() }

func (s *Servicio) duracionVencimiento(medio string) time.Duration {
	if medio == MedioDeUna {
		return duracionDeUna
	}
	return duracionEfectivo
}

func (s *Servicio) evaluarVencimiento(t *Tarea) bool {
	if t.EstadoPago != PagoPorConfirmar || t.PagoVenceEn == nil {
		return false
	}
	if !s.ahora().Before(*t.PagoVenceEn) {
		t.EstadoPago = PagoVencido
		return true
	}
	return false
}

func (s *Servicio) Crear(t Tarea) (Tarea, error) {
	t.Estado = "pendiente" // Fase 2: siempre se fija inicial
	if t.Dueno == "" {
		return t, fmt.Errorf("%w: el dueño es obligatorio", ErrInvalido)
	}
	if msj := validar(t); msj != "" {
		return t, fmt.Errorf("%w: %s", ErrInvalido, msj)
	}

	existe, err := s.repo.ExisteCategoria(t.CategoriaID)
	if err != nil {
		return t, err
	}
	if !existe {
		return t, fmt.Errorf("%w: la categoria no existe", ErrInvalido)
	}

	if err := s.repo.Crear(&t); err != nil {
		return t, err
	}

	if s.avisos != nil {
		s.avisos.Enviar(t.Dueno, Aviso{
			Tipo:   "tarea_nueva",
			ID:     t.ID,
			Estado: t.Estado,
		})
	}
	return t, nil
}

func (s *Servicio) Actualizar(id uint, cambios Tarea) (Tarea, error) {
	if msj := validar(cambios); msj != "" {
		return Tarea{}, fmt.Errorf("%w: %s", ErrInvalido, msj)
	}
	t, err := s.repo.Buscar(id)
	if err != nil {
		return t, err
	}

	t.Descripcion, t.Recompensa = cambios.Descripcion, cambios.Recompensa
	err = s.repo.Guardar(&t)
	return t, err
}

func (s *Servicio) CambiarEstado(id uint, nuevo string) (Tarea, error) {
	if !EstadosValidos[nuevo] {
		return Tarea{}, fmt.Errorf("%w: estado no permitido: %s", ErrInvalido, nuevo)
	}
	t, err := s.repo.Buscar(id)
	if err != nil {
		return t, err
	}
	if !PuedePasar(t.Estado, nuevo) {
		return t, fmt.Errorf("%w: de %s no se puede pasar a %s", ErrTransicion, t.Estado, nuevo)
	}

	if nuevo == "cancelada" && t.EstadoPago == PagoPorConfirmar {
		ahora := s.ahora()
		t.EstadoPago = PagoAnulado
		t.PagoAnuladoEn = &ahora
	}

	t.Estado = nuevo
	if err := s.repo.Guardar(&t); err != nil {
		return t, err
	}

	if s.avisos != nil && t.Dueno != "" {
		s.avisos.Enviar(t.Dueno, Aviso{
			Tipo:   "estado_cambiado",
			ID:     t.ID,
			Estado: t.Estado,
		})
	}
	return t, nil
}

func (s *Servicio) iniciarPago(id uint, medio string) (Tarea, error) {
	t, err := s.repo.Buscar(id)
	if err != nil {
		return t, err
	}
	if t.Estado == "cancelada" {
		return t, fmt.Errorf("%w: el registro está cancelado", ErrConflicto)
	}
	if t.EstadoPago == PagoPagado {
		return t, fmt.Errorf("%w: el registro ya fue pagado", ErrInvalido)
	}

	if s.evaluarVencimiento(&t) {
		if err := s.repo.Guardar(&t); err != nil {
			return t, err
		}
	} else if t.EstadoPago == PagoPorConfirmar {
		return t, fmt.Errorf("%w: ya existe un pago por confirmar", ErrConflicto)
	}

	creado := s.ahora()
	t.MedioPago = medio
	t.ComprobantePago = ""
	t.PagoCreadoEn = &creado
	t.PagoAnuladoEn = nil

	if medio == MedioTarjeta {
		confirmado := creado
		t.EstadoPago = PagoPagado
		t.ReferenciaPago = ""
		t.PagoVenceEn = nil
		t.PagoConfirmadoEn = &confirmado
		if t.Estado == "pendiente" || t.Estado == "en_progreso" {
			t.Estado = "completada"
		}
		if err := s.repo.Guardar(&t); err != nil {
			return t, err
		}
		if s.avisos != nil && t.Dueno != "" {
			s.avisos.Enviar(t.Dueno, Aviso{
				Tipo:   "pago_confirmado",
				ID:     t.ID,
				Estado: t.Estado,
			})
		}
		return t, nil
	}

	vence := creado.Add(s.duracionVencimiento(medio))
	t.EstadoPago = PagoPorConfirmar
	t.PagoVenceEn = &vence
	t.PagoConfirmadoEn = nil
	if medio == MedioDeUna {
		n := s.seqRef.Add(1)
		t.ReferenciaPago = fmt.Sprintf("DEUNA-%d-%d-%d", t.ID, creado.Unix(), n)
	} else {
		t.ReferenciaPago = ""
	}

	if err := s.repo.Guardar(&t); err != nil {
		return t, err
	}
	return t, nil
}

// Criterio 8: iniciar pago en efectivo en el local (vence en 2 horas).
func (s *Servicio) PagarEfectivo(id uint) (Tarea, error) {
	return s.iniciarPago(id, MedioEfectivo)
}

// Criterio 1 y 6: iniciar pago con DeUna (referencia única, por_confirmar, sin cambiar estado del registro).
func (s *Servicio) PagarDeUna(id uint) (Tarea, error) {
	return s.iniciarPago(id, MedioDeUna)
}

// Pago directo con tarjeta (para cubrir Criterio 3, 4 y 6).
func (s *Servicio) PagarTarjeta(id uint) (Tarea, error) {
	return s.iniciarPago(id, MedioTarjeta)
}

// Criterio 8 y 9: confirmar pago en efectivo por rol del negocio (sin comprobante).
func (s *Servicio) ConfirmarEfectivo(id uint, rol string) (Tarea, error) {
	if rol != "admin" {
		return Tarea{}, ErrProhibido
	}
	t, err := s.repo.Buscar(id)
	if err != nil {
		return t, err
	}
	if t.EstadoPago == PagoAnulado || t.Estado == "cancelada" {
		return t, fmt.Errorf("%w: el pago fue anulado porque el registro está cancelado", ErrConflicto)
	}
	if t.EstadoPago == PagoPagado {
		return t, fmt.Errorf("%w: el registro ya fue pagado", ErrInvalido)
	}

	if s.evaluarVencimiento(&t) {
		_ = s.repo.Guardar(&t)
		return t, fmt.Errorf("%w: el pago en efectivo venció tras 2 horas", ErrInvalido)
	}
	if t.EstadoPago != PagoPorConfirmar || t.MedioPago != MedioEfectivo {
		return t, fmt.Errorf("%w: no hay un pago en efectivo por confirmar", ErrInvalido)
	}

	confirmado := s.ahora()
	t.EstadoPago = PagoPagado
	t.PagoConfirmadoEn = &confirmado
	if t.Estado == "pendiente" || t.Estado == "en_progreso" {
		t.Estado = "completada"
	}

	if err := s.repo.Guardar(&t); err != nil {
		return t, err
	}

	if s.avisos != nil && t.Dueno != "" {
		s.avisos.Enviar(t.Dueno, Aviso{
			Tipo:   "pago_confirmado",
			ID:     t.ID,
			Estado: t.Estado,
		})
	}
	return t, nil
}

// Criterio 2, 3, 5 y 9: confirmar pago DeUna con número de comprobante (solo rol del negocio).
func (s *Servicio) ConfirmarDeUna(id uint, rol string, comprobante string) (Tarea, error) {
	if rol != "admin" {
		return Tarea{}, ErrProhibido
	}
	if strings.TrimSpace(comprobante) == "" {
		return Tarea{}, fmt.Errorf("%w: el número de comprobante es obligatorio", ErrInvalido)
	}

	t, err := s.repo.Buscar(id)
	if err != nil {
		return t, err
	}
	if t.EstadoPago == PagoAnulado || t.Estado == "cancelada" {
		return t, fmt.Errorf("%w: el pago fue anulado porque el registro está cancelado", ErrConflicto)
	}
	if t.EstadoPago == PagoPagado {
		return t, fmt.Errorf("%w: el registro ya fue pagado", ErrInvalido)
	}

	if s.evaluarVencimiento(&t) {
		_ = s.repo.Guardar(&t)
		return t, fmt.Errorf("%w: el pago DeUna venció tras 24 horas", ErrInvalido)
	}
	if t.EstadoPago != PagoPorConfirmar || t.MedioPago != MedioDeUna {
		return t, fmt.Errorf("%w: no hay un pago DeUna por confirmar", ErrInvalido)
	}

	confirmado := s.ahora()
	t.ComprobantePago = strings.TrimSpace(comprobante)
	t.EstadoPago = PagoPagado
	t.PagoConfirmadoEn = &confirmado
	if t.Estado == "pendiente" || t.Estado == "en_progreso" {
		t.Estado = "completada"
	}

	if err := s.repo.Guardar(&t); err != nil {
		return t, err
	}

	if s.avisos != nil && t.Dueno != "" {
		s.avisos.Enviar(t.Dueno, Aviso{
			Tipo:   "pago_confirmado",
			ID:     t.ID,
			Estado: t.Estado,
		})
	}
	return t, nil
}

// Criterio 7: reporte que distingue el medio de pago.
func (s *Servicio) ReporteMediosPago() ([]ReporteMedioPago, error) {
	lista, err := s.repo.Listar("")
	if err != nil {
		return nil, err
	}

	agrupado := map[string]*ReporteMedioPago{}
	for _, t := range lista {
		if t.MedioPago == "" {
			continue
		}
		rep, ok := agrupado[t.MedioPago]
		if !ok {
			rep = &ReporteMedioPago{
				MedioPago:     t.MedioPago,
				PorEstadoPago: map[string]int{},
			}
			agrupado[t.MedioPago] = rep
		}
		rep.TotalRegistros++
		estadoPago := t.EstadoPago
		if estadoPago == "" {
			estadoPago = "sin_estado"
		}
		rep.PorEstadoPago[estadoPago]++
	}

	out := make([]ReporteMedioPago, 0, len(agrupado))
	for _, rep := range agrupado {
		out = append(out, *rep)
	}
	return out, nil
}
