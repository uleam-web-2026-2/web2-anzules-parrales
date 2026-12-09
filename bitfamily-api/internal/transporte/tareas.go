package transporte

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"bitfamily-api/internal/respuesta"
	"bitfamily-api/internal/tareas"

	"github.com/go-chi/chi/v5"
)

type Tareas struct {
	Servicio *tareas.Servicio
}

func (m *Tareas) Rutas(r chi.Router) {
	r.Get("/categorias", m.listarCategorias)
	r.Get("/tareas", m.listar)
	r.Post("/tareas", m.crear)
	r.Get("/tareas/{id}", m.verUna)
	r.Put("/tareas/{id}", m.actualizar)
	r.Patch("/tareas/{id}", m.cambiarEstado)
	r.Delete("/tareas/{id}", m.borrar)
	r.Post("/tareas/{id}/pagos/efectivo", m.pagarEfectivo)
	r.Post("/tareas/{id}/pagos/efectivo/confirmar", m.confirmarEfectivo)
	r.Post("/tareas/{id}/pagos/deuna", m.pagarDeUna)
	r.Post("/tareas/{id}/pagos/deuna/confirmar", m.confirmarDeUna)
	r.Post("/tareas/{id}/pagos/tarjeta", m.pagarTarjeta)
	r.Get("/reportes/pagos", m.reportePagos)
}

func responderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, tareas.ErrNoExiste):
		respuesta.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, tareas.ErrProhibido):
		respuesta.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, tareas.ErrConflicto):
		respuesta.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, tareas.ErrInvalido), errors.Is(err, tareas.ErrTransicion):
		respuesta.Error(w, http.StatusUnprocessableEntity, err.Error())
	default:
		log.Println("error interno:", err)
		respuesta.Error(w, http.StatusInternalServerError, "no se pudo completar")
	}
}

func leerID(r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || n <= 0 {
		return 0, false
	}
	return uint(n), true
}

func resolverUsuarioPeticion(r *http.Request) (string, bool) {
	raw := r.URL.Query().Get("token")
	if raw == "" {
		raw = r.Header.Get("X-Token")
	}
	if raw == "" {
		raw = r.Header.Get("X-Usuario")
	}
	usuario, _, ok := resolverIdentidadToken(raw)
	return usuario, ok
}

func resolverRolPeticion(r *http.Request) (string, bool) {
	raw := r.URL.Query().Get("token")
	if raw == "" {
		raw = r.Header.Get("X-Token")
	}
	if raw == "" {
		raw = r.Header.Get("X-Usuario")
	}
	_, rol, ok := resolverIdentidadToken(raw)
	return rol, ok
}

func (m *Tareas) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := m.Servicio.Listar(r.URL.Query().Get("estado"))
	if err != nil {
		responderError(w, err)
		return
	}
	var res []TareaRespuesta
	for _, t := range lista {
		res = append(res, nuevaRespuesta(t))
	}
	respuesta.JSON(w, http.StatusOK, res)
}

func (m *Tareas) crear(w http.ResponseWriter, r *http.Request) {
	dueno, ok := resolverUsuarioPeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin sesión: falta el token o no es válido")
		return
	}
	var p TareaPeticion
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	nueva := p.aEntidad()
	nueva.Dueno = dueno
	creado, err := m.Servicio.Crear(nueva)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusCreated, nuevaRespuesta(creado))
}

func (m *Tareas) verUna(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	t, err := m.Servicio.Buscar(id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	var p TareaPeticion
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	t, err := m.Servicio.Actualizar(id, p.aEntidad())
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	var pedido struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	t, err := m.Servicio.CambiarEstado(id, pedido.Estado)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := m.Servicio.Borrar(id); err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, map[string]uint{"borrada": id})
}

func (m *Tareas) listarCategorias(w http.ResponseWriter, r *http.Request) {
	lista, err := m.Servicio.ListarCategorias()
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, lista)
}

func (m *Tareas) pagarEfectivo(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	t, err := m.Servicio.PagarEfectivo(id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) confirmarEfectivo(w http.ResponseWriter, r *http.Request) {
	rol, ok := resolverRolPeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin sesión: falta el token o no es válido")
		return
	}
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	t, err := m.Servicio.ConfirmarEfectivo(id, rol)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) pagarDeUna(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	t, err := m.Servicio.PagarDeUna(id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) confirmarDeUna(w http.ResponseWriter, r *http.Request) {
	rol, ok := resolverRolPeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin sesión: falta el token o no es válido")
		return
	}
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	var body struct {
		Comprobante string `json:"comprobante"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	t, err := m.Servicio.ConfirmarDeUna(id, rol, body.Comprobante)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) pagarTarjeta(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		respuesta.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	t, err := m.Servicio.PagarTarjeta(id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, nuevaRespuesta(t))
}

func (m *Tareas) reportePagos(w http.ResponseWriter, r *http.Request) {
	rep, err := m.Servicio.ReporteMediosPago()
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, rep)
}
