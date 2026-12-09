package tareas

import "errors"

var (
	ErrNoExiste   = errors.New("no existe la tarea")
	ErrInvalido   = errors.New("datos no válidos")
	ErrTransicion = errors.New("transición no permitida")
	ErrProhibido  = errors.New("acción permitida solo para el rol del negocio")
	ErrConflicto  = errors.New("conflicto con el estado actual del pago")
)
