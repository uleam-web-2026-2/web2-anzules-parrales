package transporte

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"bitfamily-api/internal/respuesta"
	"bitfamily-api/internal/tareas"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type suscripcionWS struct {
	usuario string
	rol     string
	canal   chan tareas.Aviso
}

type Avisos struct {
	origen string
	mu     sync.Mutex
	subs   []*suscripcionWS
}

func NuevosAvisos(origen string) *Avisos {
	return &Avisos{
		origen: origen,
		subs:   make([]*suscripcionWS, 0),
	}
}

func resolverIdentidadToken(token string) (usuario string, rol string, ok bool) {
	switch strings.TrimSpace(token) {
	case "token-ana":
		return "ana", "usuario", true
	case "token-eva":
		return "eva", "usuario", true
	case "token-luis":
		return "luis", "admin", true
	default:
		return "", "", false
	}
}

func (a *Avisos) Suscribir(quien, rol string) *suscripcionWS {
	sub := &suscripcionWS{
		usuario: quien,
		rol:     rol,
		canal:   make(chan tareas.Aviso, 4),
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.subs = append(a.subs, sub)
	return sub
}

func (a *Avisos) Quitar(sub *suscripcionWS) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, actual := range a.subs {
		if actual == sub {
			a.subs = append(a.subs[:i], a.subs[i+1:]...)
			close(sub.canal)
			break
		}
	}
}

func (a *Avisos) Enviar(quien string, av tareas.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, sub := range a.subs {
		debeRecibir := false
		if av.Tipo == "tarea_nueva" {
			debeRecibir = sub.rol == "admin" && sub.usuario != quien
		} else {
			debeRecibir = sub.usuario == quien
		}
		if !debeRecibir {
			continue
		}
		select {
		case sub.canal <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	quien, rol, ok := resolverIdentidadToken(r.URL.Query().Get("token"))
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin sesión: falta el token o no es válido")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen},
	})
	if err != nil {
		return // Accept ya respondió 403 si el origen no coincide
	}
	defer conn.CloseNow()

	sub := a.Suscribir(quien, rol)
	defer a.Quitar(sub)

	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return
		case av, ok := <-sub.canal:
			if !ok {
				return
			}
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}