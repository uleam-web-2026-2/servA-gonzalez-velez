package transporte

import (
	"context"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

// Avisos mantiene las conexiones WebSocket abiertas agrupadas por usuario
// para enviar cada aviso únicamente a quien le corresponde.
type Avisos struct {
	tokens  *sesion.Tokens
	origen  string
	mu      sync.Mutex
	canales map[string][]chan reservas.Aviso
}

var _ reservas.Avisador = (*Avisos)(nil)

// NuevosAvisos crea el gestor de conexiones WebSocket restringido al origen indicado.
func NuevosAvisos(tokens *sesion.Tokens, origen string) *Avisos {
	return &Avisos{
		tokens:  tokens,
		origen:  origen,
		canales: make(map[string][]chan reservas.Aviso),
	}
}

// Enviar entrega un aviso únicamente a los canales abiertos de quien.
func (a *Avisos) Enviar(quien string, av reservas.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.canales[quien] {
		select {
		case c <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

func (a *Avisos) suscribir(quien string) (chan reservas.Aviso, func()) {
	ch := make(chan reservas.Aviso, 8)
	a.mu.Lock()
	a.canales[quien] = append(a.canales[quien], ch)
	a.mu.Unlock()

	cancelar := func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		lista := a.canales[quien]
		for i, c := range lista {
			if c == ch {
				a.canales[quien] = append(lista[:i], lista[i+1:]...)
				break
			}
		}
		if len(a.canales[quien]) == 0 {
			delete(a.canales, quien)
		}
	}
	return ch, cancelar
}

// Conectar atiende GET /ws?token=... fuera del guardia HTTP.
// Revisa el token antes de Accept y valida el origen igual que CORS.
func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil {
		respuesta.Error(w, http.StatusUnauthorized, "sin sesión: falta el token o no es válido")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen}, // el mismo origen que CORS
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()

	// context.Background() y no r.Context(), para que un Timeout de petición
	// HTTP no corte una conexión WebSocket abierta.
	ctx := conn.CloseRead(context.Background())

	ch, cancelar := a.suscribir(s.Nombre)
	defer cancelar()

	for {
		select {
		case <-ctx.Done():
			return
		case av := <-ch:
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}
