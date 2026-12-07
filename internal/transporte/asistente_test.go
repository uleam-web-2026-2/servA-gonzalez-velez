package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/asistente"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

type modeloStub struct {
	resp   string
	demora time.Duration
}

func (m modeloStub) Completar(ctx context.Context, _, _ string) (string, error) {
	if m.demora > 0 {
		select {
		case <-time.After(m.demora):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return m.resp, nil
}

func TestAsistenteLimitePorUsuarioY503(t *testing.T) {
	tokens := sesion.NuevosTokens("clave-secreta-de-prueba-32-caracteres")
	tokAna, _ := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	tokEva, _ := tokens.Emitir(sesion.Usuario{ID: 2, Nombre: "eva", Rol: sesion.RolCliente})

	cat := func() ([]reservas.Vehiculo, error) {
		return []reservas.Vehiculo{{ID: 1, Marca: "Toyota", Modelo: "Corolla", Tipo: "auto", PrecioDia: 45}}, nil
	}
	hoy := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	fin := time.Now().AddDate(0, 0, 4).Format("2006-01-02")
	okJSON := `{"entendido":true,"vehiculo_id":1,"fecha_inicio":"` + hoy + `","fecha_fin":"` + fin + `"}`

	ayudante := asistente.Nuevo(modeloStub{resp: okJSON}, cat, time.Second)
	r := chi.NewRouter()
	(&Asistente{Asistente: ayudante, Limite: 3}).Rutas(r, tokens)

	// Sin token -> 401
	w0 := httptest.NewRecorder()
	r.ServeHTTP(w0, httptest.NewRequest(http.MethodPost, "/reservas/interpretar", strings.NewReader(`{"texto":"un auto"}`)))
	if w0.Code != http.StatusUnauthorized {
		t.Fatalf("sin token esperaba 401, llegó %d", w0.Code)
	}

	// Ana hace 3 llamadas OK, la 4ta da 429
	for i := 1; i <= 4; i++ {
		req := httptest.NewRequest(http.MethodPost, "/reservas/interpretar", strings.NewReader(`{"texto":"un auto por dos días"}`))
		req.Header.Set("Authorization", "Bearer "+tokAna)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if i <= 3 && w.Code != http.StatusOK {
			t.Fatalf("llamada %d de ana esperaba 200, llegó %d: %s", i, w.Code, w.Body.String())
		}
		if i == 4 && w.Code != http.StatusTooManyRequests {
			t.Fatalf("llamada 4 de ana esperaba 429, llegó %d", w.Code)
		}
	}

	// Eva todavía tiene cupo -> 200
	reqEva := httptest.NewRequest(http.MethodPost, "/reservas/interpretar", strings.NewReader(`{"texto":"un auto por dos días"}`))
	reqEva.Header.Set("Authorization", "Bearer "+tokEva)
	wEva := httptest.NewRecorder()
	r.ServeHTTP(wEva, reqEva)
	if wEva.Code != http.StatusOK {
		t.Fatalf("eva esperaba 200, llegó %d", wEva.Code)
	}

	// Modelo lento -> 503 a tiempo
	lento := asistente.Nuevo(modeloStub{demora: 5 * time.Second}, cat, 150*time.Millisecond)
	r2 := chi.NewRouter()
	(&Asistente{Asistente: lento, Limite: 10}).Rutas(r2, tokens)
	reqL := httptest.NewRequest(http.MethodPost, "/reservas/interpretar", strings.NewReader(`{"texto":"un auto por dos días"}`))
	reqL.Header.Set("Authorization", "Bearer "+tokAna)
	wL := httptest.NewRecorder()
	r2.ServeHTTP(wL, reqL)
	if wL.Code != http.StatusServiceUnavailable {
		t.Fatalf("modelo lento esperaba 503, llegó %d", wL.Code)
	}
}
