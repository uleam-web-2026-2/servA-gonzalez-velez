package herramientas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

type repoEnMemoria struct {
	todas []reservas.Reserva
}

func (r *repoEnMemoria) ClienteExiste(uint) (bool, error)   { return true, nil }
func (r *repoEnMemoria) VehiculoExiste(uint) (bool, error)  { return true, nil }
func (r *repoEnMemoria) BorrarReserva(uint) (bool, error)   { return false, nil }
func (r *repoEnMemoria) ListarVehiculos() ([]reservas.Vehiculo, error) {
	return nil, nil
}
func (r *repoEnMemoria) ListarSucursales() ([]reservas.Sucursal, error) { return nil, nil }
func (r *repoEnMemoria) ListarClientes() ([]reservas.Cliente, error)    { return nil, nil }
func (r *repoEnMemoria) ListarUsuarios() ([]reservas.Usuario, error)    { return nil, nil }
func (r *repoEnMemoria) ListarPagos() ([]reservas.Pago, error)          { return nil, nil }

func (r *repoEnMemoria) CrearReserva(x *reservas.Reserva) error {
	x.ID = uint(len(r.todas) + 1)
	r.todas = append(r.todas, *x)
	return nil
}

func (r *repoEnMemoria) ListarReservas(estado string, _, _ int) ([]reservas.Reserva, error) {
	var out []reservas.Reserva
	for _, x := range r.todas {
		if estado == "" || x.Estado == estado {
			out = append(out, x)
		}
	}
	return out, nil
}

func (r *repoEnMemoria) ListarReservasDe(creadoPor, estado string, _, _ int) ([]reservas.Reserva, error) {
	var out []reservas.Reserva
	for _, x := range r.todas {
		if x.CreadoPor == creadoPor && (estado == "" || x.Estado == estado) {
			out = append(out, x)
		}
	}
	return out, nil
}

func (r *repoEnMemoria) BuscarReserva(id uint) (reservas.Reserva, error) {
	for _, x := range r.todas {
		if x.ID == id {
			return x, nil
		}
	}
	return reservas.Reserva{}, reservas.ErrNoEncontrado
}

func (r *repoEnMemoria) GuardarReserva(x *reservas.Reserva) error {
	for i := range r.todas {
		if r.todas[i].ID == x.ID {
			r.todas[i] = *x
			return nil
		}
	}
	return reservas.ErrNoEncontrado
}

var tokensDePrueba = sesion.NuevosTokens("secreto-de-las-pruebas-mcp-32-caracteres")

func servidorMCP(t *testing.T) (string, *repoEnMemoria) {
	t.Helper()
	repo := &repoEnMemoria{todas: []reservas.Reserva{
		{ID: 1, ClienteID: 1, VehiculoID: 1, FechaInicio: "2026-12-10", FechaFin: "2026-12-12", Total: 70, Estado: "pendiente", CreadoPor: "ana"},
		{ID: 2, ClienteID: 2, VehiculoID: 2, FechaInicio: "2026-12-11", FechaFin: "2026-12-13", Total: 56, Estado: "pendiente", CreadoPor: "eva"},
	}}
	srv := httptest.NewServer(Manejador(Nuevo(reservas.NuevoServicio(repo)), tokensDePrueba))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", repo
}

func tokenDe(t *testing.T, nombre, rol string) string {
	t.Helper()
	tk, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: nombre, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

type conBearer struct{ token string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

func conectar(t *testing.T, url, tk string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	trans := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		trans.HTTPClient = &http.Client{Transport: conBearer{tk}}
	} else if tk != "" {
		trans.Endpoint += "?token=" + tk
	}
	cli := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	s, err := cli.Connect(context.Background(), trans, nil)
	if err == nil {
		t.Cleanup(func() { _ = s.Close() })
	}
	return s, err
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s, err := conectar(t, url, tokenDe(t, "ana", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) < 3 {
		t.Fatalf("hay %d herramientas, se esperaban al menos 3", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s sin descripción o parámetros: %s", h.Name, esquema)
		}
	}
}

func TestCadaQuienVeSoloLoSuyoPorMCP(t *testing.T) {
	url, _ := servidorMCP(t)
	for _, bearer := range []bool{true, false} {
		s, err := conectar(t, url, tokenDe(t, "eva", sesion.RolCliente), bearer)
		if err != nil {
			t.Fatalf("bearer=%v: %v", bearer, err)
		}
		res := llamar(t, s, "mis_reservas", map[string]any{})
		if res.IsError || !strings.Contains(texto(res), `"creado_por":"eva"`) || strings.Contains(texto(res), `"ana"`) {
			t.Fatalf("bearer=%v, eva vio: %s", bearer, texto(res))
		}
		if res := llamar(t, s, "ver_reserva", map[string]any{"id": 1}); !res.IsError || !strings.HasPrefix(texto(res), "403") {
			t.Fatalf("bearer=%v, eva abrió reserva ajena: %s", bearer, texto(res))
		}
	}
}

func TestSinTokenSeRechazaEnMCP(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-invalido", true); err == nil {
		t.Fatal("con token inválido se conectó")
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, repo := servidorMCP(t)
	ana, _ := conectar(t, url, tokenDe(t, "ana", sesion.RolCliente), true)

	// Ana no puede usar cambiar_estado (403) y la reserva no cambia
	res := llamar(t, ana, "cambiar_estado", map[string]any{"id": 1, "estado": "confirmada"})
	if !res.IsError || !strings.HasPrefix(texto(res), "403") || repo.todas[0].Estado != "pendiente" {
		t.Fatalf("ana: %s · estado quedó %s", texto(res), repo.todas[0].Estado)
	}

	// Luis (agente) sí puede confirmar, pero respeta la máquina de estados (422)
	luis, _ := conectar(t, url, tokenDe(t, "luis", sesion.RolAgente), false)
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "confirmada"}); res.IsError {
		t.Fatalf("luis debía poder confirmar: %s", texto(res))
	}
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "pendiente"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("luis transición prohibida debía dar 422: %s", texto(res))
	}

	// Ana sí puede cancelar su propia reserva (Paso 3 de la demo)
	if res := llamar(t, ana, "cancelar_mi_reserva", map[string]any{"id": 1}); res.IsError || repo.todas[0].Estado != "cancelada" {
		t.Fatalf("ana debía poder cancelar su reserva: %s · estado %s", texto(res), repo.todas[0].Estado)
	}
}
