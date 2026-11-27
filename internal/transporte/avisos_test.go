package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

const origenPrueba = "http://localhost:5173"

var tokensDePrueba = sesion.NuevosTokens("secreto-solo-de-las-pruebas")

func servidorDeAvisos() (*Avisos, *httptest.Server) {
	avisos := NuevosAvisos(tokensDePrueba, origenPrueba)
	r := chi.NewRouter()
	r.Get("/ws", avisos.Conectar)
	return avisos, httptest.NewServer(r)
}

func urlWS(srv *httptest.Server, token string) string {
	base := strings.Replace(srv.URL, "http://", "ws://", 1) + "/ws"
	if token == "" {
		return base
	}
	return base + "?token=" + token
}

func TestWebSocketSinTokenResponde401(t *testing.T) {
	_, srv := servidorDeAvisos()
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, resp, err := websocket.Dial(ctx, urlWS(srv, ""), &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origenPrueba}},
	})
	if err == nil {
		t.Fatal("se esperaba error al conectar sin token")
	}
	if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 y llegó %+v (err=%v)", resp, err)
	}
}

func TestWebSocketOtroOrigenResponde403(t *testing.T) {
	_, srv := servidorDeAvisos()
	defer srv.Close()

	tokenAna, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, resp, err := websocket.Dial(ctx, urlWS(srv, tokenAna), &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://malo.example"}},
	})
	if err == nil {
		t.Fatal("se esperaba error desde un origen no permitido")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403 y llegó %+v (err=%v)", resp, err)
	}
}

func TestElAvisoLlegaSoloALaDuena(t *testing.T) {
	avisos, srv := servidorDeAvisos()
	defer srv.Close()

	tokenAna, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	tokenEva, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 2, Nombre: "eva", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}

	ctxDial, cancelDial := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelDial()

	opts := &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origenPrueba}},
	}

	connAna, respAna, err := websocket.Dial(ctxDial, urlWS(srv, tokenAna), opts)
	if err != nil {
		t.Fatalf("no se pudo conectar ana (resp=%+v): %v", respAna, err)
	}
	defer connAna.CloseNow()

	connEva, respEva, err := websocket.Dial(ctxDial, urlWS(srv, tokenEva), opts)
	if err != nil {
		t.Fatalf("no se pudo conectar eva (resp=%+v): %v", respEva, err)
	}
	defer connEva.CloseNow()

	esperado := reservas.Aviso{Tipo: "estado_cambiado", ID: 1, Estado: "confirmada"}
	avisos.Enviar("ana", esperado)

	ctxAna, cancelAna := context.WithTimeout(context.Background(), time.Second)
	defer cancelAna()
	var recibido reservas.Aviso
	if err := wsjson.Read(ctxAna, connAna, &recibido); err != nil {
		t.Fatalf("ana no recibió su aviso: %v", err)
	}
	if recibido != esperado {
		t.Fatalf("ana recibió %+v, se esperaba %+v", recibido, esperado)
	}

	// Eva (mismo rol) no debe recibir nada en medio segundo.
	ctxEva, cancelEva := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelEva()
	var inesperado reservas.Aviso
	if err := wsjson.Read(ctxEva, connEva, &inesperado); err == nil {
		t.Fatalf("eva no debía recibir el aviso de ana, pero recibió %+v", inesperado)
	}
}
