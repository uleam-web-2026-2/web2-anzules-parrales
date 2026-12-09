package tareas

import (
	"errors"
	"testing"
	"time"
)

func TestCriterio8_EfectivoDosHorasYNoRepaga(t *testing.T) {
	repo := newRepoMemoria()
	srv := NuevoServicio(repo)

	base := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	actual := base
	srv.ConReloj(func() time.Time { return actual })

	creada, err := srv.Crear(Tarea{
		CategoriaID: 1,
		Dueno:       "ana",
		Descripcion: "Pago en local",
		Recompensa:  20,
	})
	if err != nil {
		t.Fatalf("error al crear tarea: %v", err)
	}

	pagada1, err := srv.PagarEfectivo(creada.ID)
	if err != nil {
		t.Fatalf("error al iniciar efectivo: %v", err)
	}
	if pagada1.EstadoPago != PagoPorConfirmar || pagada1.MedioPago != MedioEfectivo {
		t.Fatalf("esperaba pago efectivo por_confirmar, obtuve medio=%q estado=%q", pagada1.MedioPago, pagada1.EstadoPago)
	}

	// Avanzamos 2 horas sin esperar tiempo real
	actual = base.Add(2 * time.Hour)
	if _, err := srv.ConfirmarEfectivo(creada.ID, "admin"); err == nil {
		t.Fatal("esperaba error al confirmar pago vencido tras 2 horas")
	}

	// Queda libre para pagar otra vez
	pagada2, err := srv.PagarEfectivo(creada.ID)
	if err != nil {
		t.Fatalf("esperaba poder pagar de nuevo tras vencimiento, error: %v", err)
	}

	// Confirmar dentro de las 2 horas (sin comprobante) con rol de negocio ("admin")
	actual = actual.Add(30 * time.Minute)
	confirmada, err := srv.ConfirmarEfectivo(pagada2.ID, "admin")
	if err != nil {
		t.Fatalf("error al confirmar efectivo: %v", err)
	}
	if confirmada.EstadoPago != PagoPagado {
		t.Fatalf("esperaba estado pago %q, obtuve %q", PagoPagado, confirmada.EstadoPago)
	}

	// No se puede volver a pagar un registro ya pagado
	if _, err := srv.PagarEfectivo(creada.ID); err == nil {
		t.Fatal("no debería permitirse volver a pagar un registro ya pagado")
	}
}

func TestCriterio9_CancelarConPagoPorConfirmarAnulaYDaConflicto(t *testing.T) {
	repo := newRepoMemoria()
	srv := NuevoServicio(repo)

	creada, err := srv.Crear(Tarea{
		CategoriaID: 1,
		Dueno:       "ana",
		Descripcion: "Tarea a cancelar",
		Recompensa:  15,
	})
	if err != nil {
		t.Fatalf("error al crear tarea: %v", err)
	}

	if _, err := srv.PagarEfectivo(creada.ID); err != nil {
		t.Fatalf("error al iniciar pago: %v", err)
	}

	cancelada, err := srv.CambiarEstado(creada.ID, "cancelada")
	if err != nil {
		t.Fatalf("error al cancelar tarea: %v", err)
	}
	if cancelada.Estado != "cancelada" || cancelada.EstadoPago != PagoAnulado {
		t.Fatalf("esperaba tarea cancelada y pago anulado, obtuve estado=%q pago=%q", cancelada.Estado, cancelada.EstadoPago)
	}

	_, err = srv.ConfirmarEfectivo(creada.ID, "admin")
	if !errors.Is(err, ErrConflicto) {
		t.Fatalf("esperaba ErrConflicto, obtuve: %v", err)
	}
}
