package tareas

import (
	"errors"
	"testing"
	"time"
)

func TestCriterio2_SoloNegocioConfirmaDeUnaConComprobante(t *testing.T) {
	repo := newRepoMemoria()
	srv := NuevoServicio(repo)

	creada, err := srv.Crear(Tarea{
		CategoriaID: 1,
		Dueno:       "ana",
		Descripcion: "Compra con DeUna",
		Recompensa:  30,
	})
	if err != nil {
		t.Fatalf("error al crear tarea: %v", err)
	}

	iniciada, err := srv.PagarDeUna(creada.ID)
	if err != nil {
		t.Fatalf("error al pagar con DeUna: %v", err)
	}
	if iniciada.ReferenciaPago == "" {
		t.Fatal("esperaba referencia única en pago DeUna")
	}
	if iniciada.EstadoPago != PagoPorConfirmar {
		t.Fatalf("esperaba estado pago %q, obtuve %q", PagoPorConfirmar, iniciada.EstadoPago)
	}
	if iniciada.Estado != "pendiente" {
		t.Fatalf("esperaba que el registro siga en %q mientras está por confirmar, obtuve %q", "pendiente", iniciada.Estado)
	}

	// Rol no negocio ("usuario") recibe ErrProhibido (403)
	if _, err := srv.ConfirmarDeUna(creada.ID, "usuario", "COMP-123"); !errors.Is(err, ErrProhibido) {
		t.Fatalf("esperaba ErrProhibido para rol usuario, obtuve: %v", err)
	}

	// Sin comprobante debe fallar con ErrInvalido
	if _, err := srv.ConfirmarDeUna(creada.ID, "admin", ""); !errors.Is(err, ErrInvalido) {
		t.Fatalf("esperaba ErrInvalido sin comprobante, obtuve: %v", err)
	}

	// Rol negocio ("admin") con comprobante confirma correctamente
	confirmada, err := srv.ConfirmarDeUna(creada.ID, "admin", "COMP-123")
	if err != nil {
		t.Fatalf("error al confirmar DeUna: %v", err)
	}
	if confirmada.EstadoPago != PagoPagado {
		t.Fatalf("esperaba estado pago %q, obtuve %q", PagoPagado, confirmada.EstadoPago)
	}
}

func TestCriterio4_RegistroYaPagadoNoSeVuelveAPagar(t *testing.T) {
	repo := newRepoMemoria()
	srv := NuevoServicio(repo)

	creada, err := srv.Crear(Tarea{
		CategoriaID: 1,
		Dueno:       "ana",
		Descripcion: "Tarea pagada con tarjeta",
		Recompensa:  40,
	})
	if err != nil {
		t.Fatalf("error al crear tarea: %v", err)
	}

	if _, err := srv.PagarTarjeta(creada.ID); err != nil {
		t.Fatalf("error al pagar con tarjeta: %v", err)
	}

	if _, err := srv.PagarDeUna(creada.ID); err == nil {
		t.Fatal("no debería permitir pagar con DeUna un registro ya pagado")
	}
	if _, err := srv.PagarEfectivo(creada.ID); err == nil {
		t.Fatal("no debería permitir pagar en efectivo un registro ya pagado")
	}
	if _, err := srv.PagarTarjeta(creada.ID); err == nil {
		t.Fatal("no debería permitir pagar con tarjeta un registro ya pagado")
	}
}

func TestCriterio5_DeUnaVenceEn24HorasYDejaLibre(t *testing.T) {
	repo := newRepoMemoria()
	srv := NuevoServicio(repo)

	base := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	actual := base
	srv.ConReloj(func() time.Time { return actual })

	creada, err := srv.Crear(Tarea{
		CategoriaID: 1,
		Dueno:       "ana",
		Descripcion: "Pago DeUna 24h",
		Recompensa:  25,
	})
	if err != nil {
		t.Fatalf("error al crear tarea: %v", err)
	}

	if _, err := srv.PagarDeUna(creada.ID); err != nil {
		t.Fatalf("error al iniciar DeUna: %v", err)
	}

	// Avanzamos 24 horas sin esperar tiempo real
	actual = base.Add(24 * time.Hour)
	if _, err := srv.ConfirmarDeUna(creada.ID, "admin", "COMP-999"); err == nil {
		t.Fatal("esperaba error al confirmar pago DeUna vencido tras 24 horas")
	}

	// Queda libre para pagar otra vez (por ejemplo con tarjeta o DeUna)
	pagadaTarjeta, err := srv.PagarTarjeta(creada.ID)
	if err != nil {
		t.Fatalf("esperaba poder pagar con tarjeta tras vencimiento de DeUna, error: %v", err)
	}
	if pagadaTarjeta.EstadoPago != PagoPagado || pagadaTarjeta.MedioPago != MedioTarjeta {
		t.Fatalf("esperaba pagado con tarjeta, obtuve medio=%q estado=%q", pagadaTarjeta.MedioPago, pagadaTarjeta.EstadoPago)
	}
}
