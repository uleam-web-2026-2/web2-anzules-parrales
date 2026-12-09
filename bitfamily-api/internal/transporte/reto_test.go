package transporte

import (
	"testing"
	"time"

	"bitfamily-api/internal/tareas"
)

func TestRetoAvisaSoloAAdminAlCrearTarea(t *testing.T) {
	av := NuevosAvisos("http://localhost:5173")

	subAdmin := av.Suscribir("luis", "admin")
	defer av.Quitar(subAdmin)

	subMismoRol := av.Suscribir("eva", "usuario")
	defer av.Quitar(subMismoRol)

	subCreador := av.Suscribir("ana", "usuario")
	defer av.Quitar(subCreador)

	av.Enviar("ana", tareas.Aviso{
		Tipo:   "tarea_nueva",
		ID:     10,
		Estado: "pendiente",
	})

	select {
	case msg := <-subAdmin.canal:
		if msg.Tipo != "tarea_nueva" || msg.ID != 10 {
			t.Fatalf("aviso inesperado para admin: %+v", msg)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("se esperaba que el admin ('luis') recibiera 'tarea_nueva'")
	}

	select {
	case msg := <-subMismoRol.canal:
		t.Fatalf("no debía llegar aviso a 'eva' (rol usuario): %+v", msg)
	case <-time.After(150 * time.Millisecond):
	}

	select {
	case msg := <-subCreador.canal:
		t.Fatalf("no debía llegar aviso al creador 'ana': %+v", msg)
	case <-time.After(150 * time.Millisecond):
	}
}