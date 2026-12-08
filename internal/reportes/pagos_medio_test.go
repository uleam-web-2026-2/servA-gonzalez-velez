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

type fuentePagosFalsa struct {
	solicitudes []reservas.SolicitudPago
}

func (f fuentePagosFalsa) ListarSolicitudesPago() ([]reservas.SolicitudPago, error) {
	return f.solicitudes, nil
}

func TestGraphQLReportesDistinguenMedioDePago(t *testing.T) {
	fuente := fuenteFalsa{
		vehiculos: []reservas.Vehiculo{
			{ID: 1, Marca: "Toyota", Modelo: "Corolla", Tipo: "auto", PrecioDia: 45},
		},
		reservas: []reservas.Reserva{
			{ID: 1, VehiculoID: 1, Estado: "pagada", FechaInicio: "2026-12-01", FechaFin: "2026-12-03", Total: 90},
			{ID: 2, VehiculoID: 1, Estado: "pagada", FechaInicio: "2026-12-05", FechaFin: "2026-12-06", Total: 45},
		},
	}
	m, err := NuevoManejador(fuente)
	if err != nil {
		t.Fatal(err)
	}
	m.ConPagos(fuentePagosFalsa{solicitudes: []reservas.SolicitudPago{
		{ID: 1, ReservaID: 1, Medio: reservas.MedioDeUna, Estado: reservas.PagoAprobado, Monto: 9000, MontoCobrado: 9000},
		{ID: 2, ReservaID: 2, Medio: reservas.MedioEfectivo, Estado: reservas.PagoAprobado, Monto: 4500, MontoCobrado: 4500},
	}})

	tokens := sesion.NuevosTokens("clave-secreta-de-prueba-32-caracteres")
	r := chi.NewRouter()
	m.Rutas(r, tokens)
	tokAgente, _ := tokens.Emitir(sesion.Usuario{ID: 3, Nombre: "luis", Rol: sesion.RolAgente})

	body, _ := json.Marshal(map[string]string{
		"query": `{ pagosPorMedio { medio cantidad aprobados total } vehiculosMasReservados { marca reservas { id medioPago } } }`,
	})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tokAgente)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperaba 200, llegó %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			PagosPorMedio []struct {
				Medio     string  `json:"medio"`
				Cantidad  int     `json:"cantidad"`
				Aprobados int     `json:"aprobados"`
				Total     float64 `json:"total"`
			} `json:"pagosPorMedio"`
		} `json:"data"`
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Errors) > 0 {
		t.Fatalf("no esperaba errores GraphQL: %v", resp.Errors)
	}
	if len(resp.Data.PagosPorMedio) != 2 {
		t.Fatalf("esperaba 2 medios de pago (deuna y efectivo), llegaron %+v", resp.Data.PagosPorMedio)
	}
}
