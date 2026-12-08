package transporte

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

func TestCriterio2_HTTP_ClienteRecibe403YAgenteConfirmaDeUna(t *testing.T) {
	r, tokens, repo, _ := routerPagosPrueba()
	tokCliente, _ := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	tokAgente, _ := tokens.Emitir(sesion.Usuario{ID: 2, Nombre: "luis", Rol: sesion.RolAgente})

	// 1. Cliente paga con DeUna -> 201 con referencia única y estado por_confirmar
	req := httptest.NewRequest(http.MethodPost, "/reservas/1/pago", bytes.NewBufferString(`{"medio":"deuna"}`))
	req.Header.Set("Authorization", "Bearer "+tokCliente)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperaba 201 al pagar con DeUna, llegó %d: %s", w.Code, w.Body.String())
	}
	var sol reservas.SolicitudPago
	if err := json.Unmarshal(w.Body.Bytes(), &sol); err != nil {
		t.Fatal(err)
	}
	if sol.Referencia == "" || sol.Estado != reservas.PagoPorConfirmar || sol.Medio != reservas.MedioDeUna {
		t.Fatalf("respuesta DeUna inesperada: %+v", sol)
	}

	// 2. Cliente intenta confirmar -> 403 Forbidden
	reqCli := httptest.NewRequest(http.MethodPost, "/reservas/1/pago/confirmar", bytes.NewBufferString(`{"comprobante":"COMP-1"}`))
	reqCli.Header.Set("Authorization", "Bearer "+tokCliente)
	wCli := httptest.NewRecorder()
	r.ServeHTTP(wCli, reqCli)
	if wCli.Code != http.StatusForbidden {
		t.Fatalf("cliente debía recibir 403 al confirmar DeUna, llegó %d", wCli.Code)
	}

	// 3. Agente confirma con comprobante -> 200 y reserva pagada
	reqAg := httptest.NewRequest(http.MethodPost, "/reservas/1/pago/confirmar", bytes.NewBufferString(`{"comprobante":"COMP-9001"}`))
	reqAg.Header.Set("Authorization", "Bearer "+tokAgente)
	wAg := httptest.NewRecorder()
	r.ServeHTTP(wAg, reqAg)
	if wAg.Code != http.StatusOK {
		t.Fatalf("agente debía recibir 200 al confirmar DeUna, llegó %d: %s", wAg.Code, wAg.Body.String())
	}
	if repo.datos[1].Estado != reservas.EstadoPagada {
		t.Fatalf("reserva debía quedar pagada, quedó %s", repo.datos[1].Estado)
	}
}
