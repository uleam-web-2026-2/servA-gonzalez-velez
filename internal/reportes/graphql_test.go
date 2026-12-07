package reportes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

type fuenteFalsa struct {
	reservas  []reservas.Reserva
	vehiculos []reservas.Vehiculo
}

func (f fuenteFalsa) ListarReservas(string, int, int) ([]reservas.Reserva, error) {
	return f.reservas, nil
}
func (f fuenteFalsa) ListarVehiculos() ([]reservas.Vehiculo, error) { return f.vehiculos, nil }

func routerDePrueba(t *testing.T) (*chi.Mux, *sesion.Tokens) {
	t.Helper()
	fuente := fuenteFalsa{
		vehiculos: []reservas.Vehiculo{
			{ID: 1, Marca: "Toyota", Modelo: "Corolla", Tipo: "auto", PrecioDia: 45},
			{ID: 2, Marca: "Ford", Modelo: "Ranger", Tipo: "camioneta", PrecioDia: 70},
		},
		reservas: []reservas.Reserva{
			{ID: 1, VehiculoID: 1, Estado: "pagada", FechaInicio: "2026-12-01", FechaFin: "2026-12-03", Total: 90},
			{ID: 2, VehiculoID: 1, Estado: "confirmada", FechaInicio: "2026-12-05", FechaFin: "2026-12-06", Total: 45},
			{ID: 3, VehiculoID: 2, Estado: "pagada", FechaInicio: "2026-12-08", FechaFin: "2026-12-10", Total: 140},
		},
	}
	m, err := NuevoManejador(fuente)
	if err != nil {
		t.Fatal(err)
	}
	tokens := sesion.NuevosTokens("clave-secreta-de-prueba-32-caracteres")
	r := chi.NewRouter()
	m.Rutas(r, tokens)
	return r, tokens
}

func TestGraphQLReportesConAgente(t *testing.T) {
	r, tokens := routerDePrueba(t)
	tokAgente, _ := tokens.Emitir(sesion.Usuario{ID: 3, Nombre: "luis", Rol: sesion.RolAgente})

	consultas := []string{
		`{ reservasPorEstado { estado cantidad total } }`,
		`{ vehiculosMasReservados(limite: 2) { vehiculoId marca modelo cantidadReservas ingresosTotales } }`,
	}
	for _, q := range consultas {
		body, _ := json.Marshal(map[string]string{"query": q})
		req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tokAgente)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("esperaba 200, llegó %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp["errors"] != nil {
			t.Fatalf("no esperaba errors: %v", resp["errors"])
		}
		if resp["data"] == nil {
			t.Fatalf("esperaba data en respuesta: %v", resp)
		}
	}
}

func TestGraphQLRechazaSinTokenYConRolCliente(t *testing.T) {
	r, tokens := routerDePrueba(t)
	tokCliente, _ := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	body, _ := json.Marshal(map[string]string{"query": `{ reservasPorEstado { estado cantidad } }`})

	// Sin token -> 401
	req1 := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusUnauthorized {
		t.Fatalf("sin token esperaba 401, llegó %d", w1.Code)
	}

	// Rol cliente -> 403
	req2 := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req2.Header.Set("Authorization", "Bearer "+tokCliente)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("con rol cliente esperaba 403, llegó %d", w2.Code)
	}
}

func TestGraphQLRechazaConsultaProfunda(t *testing.T) {
	r, tokens := routerDePrueba(t)
	tokAgente, _ := tokens.Emitir(sesion.Usuario{ID: 3, Nombre: "luis", Rol: sesion.RolAgente})

	// Profundidad 6 > MaxProfundidad (5)
	profunda := `{ vehiculosMasReservados { reservas { vehiculo { reservas { vehiculo { marca } } } } } }`
	body, _ := json.Marshal(map[string]string{"query": profunda})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tokAgente)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("esperaba 400 por profundidad excesiva, llegó %d: %s", w.Code, w.Body.String())
	}
}
