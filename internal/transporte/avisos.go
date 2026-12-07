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

// Avisos mantiene las conexiones WebSocket abiertas agrupadas por usuario y por rol
// para enviar cada aviso únicamente a quien le corresponde.
type Avisos struct {
	tokens   *sesion.Tokens
	origenes []string
	mu       sync.Mutex
	canales  map[string][]chan reservas.Aviso
	porRol   map[string][]chan reservas.Aviso
}

var _ reservas.Avisador = (*Avisos)(nil)

// NuevosAvisos crea el gestor de conexiones WebSocket restringido a los orígenes indicados.
func NuevosAvisos(tokens *sesion.Tokens, origenes ...string) *Avisos {
	return &Avisos{
		tokens:   tokens,
		origenes: origenes,
		canales:  make(map[string][]chan reservas.Aviso),
		porRol:   make(map[string][]chan reservas.Aviso),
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

// AvisarAlNegocio entrega un aviso a todos los usuarios conectados del rol que administra.
func (a *Avisos) AvisarAlNegocio(av reservas.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.porRol[sesion.RolAgente] {
		select {
		case c <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

func quitarCanal(lista []chan reservas.Aviso, objetivo chan reservas.Aviso) []chan reservas.Aviso {
	for i, c := range lista {
		if c == objetivo {
			return append(lista[:i], lista[i+1:]...)
		}
	}
	return lista
}

func (a *Avisos) suscribir(quien, rol string) (chan reservas.Aviso, func()) {
	ch := make(chan reservas.Aviso, 8)
	a.mu.Lock()
	a.canales[quien] = append(a.canales[quien], ch)
	a.porRol[rol] = append(a.porRol[rol], ch)
	a.mu.Unlock()

	cancelar := func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.canales[quien] = quitarCanal(a.canales[quien], ch)
		if len(a.canales[quien]) == 0 {
			delete(a.canales, quien)
		}
		a.porRol[rol] = quitarCanal(a.porRol[rol], ch)
		if len(a.porRol[rol]) == 0 {
			delete(a.porRol, rol)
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
		OriginPatterns: a.origenes, // los mismos orígenes que CORS
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()

	// context.Background() y no r.Context(), para que un Timeout de petición
	// HTTP no corte una conexión WebSocket abierta.
	ctx := conn.CloseRead(context.Background())

	ch, cancelar := a.suscribir(s.Nombre, s.Rol)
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
