package transporte

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

type repoReservasMem struct {
	datos map[uint]reservas.Reserva
}

func (r *repoReservasMem) ClienteExiste(uint) (bool, error)                       { return true, nil }
func (r *repoReservasMem) VehiculoExiste(uint) (bool, error)                      { return true, nil }
func (r *repoReservasMem) CrearReserva(res *reservas.Reserva) error               { r.datos[res.ID] = *res; return nil }
func (r *repoReservasMem) ListarReservas(string, int, int) ([]reservas.Reserva, error) { return nil, nil }
func (r *repoReservasMem) ListarReservasDe(string, string, int, int) ([]reservas.Reserva, error) {
	return nil, nil
}
func (r *repoReservasMem) BuscarReserva(id uint) (reservas.Reserva, error) {
	v, ok := r.datos[id]
	if !ok {
		return reservas.Reserva{}, reservas.ErrNoEncontrado
	}
	return v, nil
}
func (r *repoReservasMem) GuardarReserva(res *reservas.Reserva) error { r.datos[res.ID] = *res; return nil }
func (r *repoReservasMem) BorrarReserva(uint) (bool, error)           { return false, nil }
func (r *repoReservasMem) ListarVehiculos() ([]reservas.Vehiculo, error) { return nil, nil }
func (r *repoReservasMem) ListarSucursales() ([]reservas.Sucursal, error) { return nil, nil }
func (r *repoReservasMem) ListarClientes() ([]reservas.Cliente, error)   { return nil, nil }
func (r *repoReservasMem) ListarUsuarios() ([]reservas.Usuario, error)   { return nil, nil }
func (r *repoReservasMem) ListarPagos() ([]reservas.Pago, error)         { return nil, nil }

type repoPagosMem struct {
	porID map[uint]reservas.SolicitudPago
	seq   uint
}

func (p *repoPagosMem) PedirCobro(s *reservas.SolicitudPago, _ reservas.PedidoCobro) error {
	p.seq++
	s.ID = p.seq
	p.porID[s.ID] = *s
	return nil
}

func (p *repoPagosMem) UltimaSolicitud(reservaID uint) (reservas.SolicitudPago, error) {
	var ultima reservas.SolicitudPago
	ok := false
	for _, s := range p.porID {
		if s.ReservaID == reservaID && (!ok || s.ID > ultima.ID) {
			ultima = s
			ok = true
		}
	}
	if !ok {
		return reservas.SolicitudPago{}, reservas.ErrSinPagos
	}
	return ultima, nil
}

func (p *repoPagosMem) ResolverSolicitud(r reservas.CobroResuelto) (reservas.SolicitudPago, bool, error) {
	for id, s := range p.porID {
		if s.Clave == r.Clave {
			if s.Estado != reservas.PagoPendiente {
				return s, false, nil
			}
			s.Estado = r.Estado
			s.MontoCobrado = r.MontoCobrado
			s.Motivo = r.Motivo
			p.porID[id] = s
			return s, true, nil
		}
	}
	return reservas.SolicitudPago{}, false, reservas.ErrNoEncontrado
}

func (p *repoPagosMem) CrearSolicitudDirecta(s *reservas.SolicitudPago) error {
	p.seq++
	s.ID = p.seq
	p.porID[s.ID] = *s
	return nil
}

func (p *repoPagosMem) ConfirmarSolicitud(id uint, comprobante string, montoCobrado int) (reservas.SolicitudPago, bool, error) {
	s, ok := p.porID[id]
	if !ok {
		return reservas.SolicitudPago{}, false, reservas.ErrNoEncontrado
	}
	if s.Estado != reservas.PagoPorConfirmar {
		return s, false, nil
	}
	s.Estado = reservas.PagoAprobado
	s.Comprobante = comprobante
	s.MontoCobrado = montoCobrado
	p.porID[id] = s
	return s, true, nil
}

func (p *repoPagosMem) MarcarVencida(id uint) error {
	if s, ok := p.porID[id]; ok && s.Estado == reservas.PagoPorConfirmar {
		s.Estado = reservas.PagoVencido
		p.porID[id] = s
	}
	return nil
}

func (p *repoPagosMem) AnularPorConfirmar(reservaID uint) (int64, error) {
	var n int64
	for id, s := range p.porID {
		if s.ReservaID == reservaID && s.Estado == reservas.PagoPorConfirmar {
			s.Estado = reservas.PagoAnulado
			p.porID[id] = s
			n++
		}
	}
	return n, nil
}

func routerPagosPrueba() (*chi.Mux, *sesion.Tokens, *repoReservasMem, *reservas.Servicio) {
	repo := &repoReservasMem{datos: map[uint]reservas.Reserva{
		1: {ID: 1, ClienteID: 1, VehiculoID: 1, FechaInicio: "2026-12-10", FechaFin: "2026-12-12", Total: 90, Estado: "pendiente", CreadoPor: "ana"},
	}}
	srv := reservas.NuevoServicio(repo)
	srv.CobrarCon(&repoPagosMem{porID: map[uint]reservas.SolicitudPago{}})

	tokens := sesion.NuevosTokens("clave-secreta-de-prueba-32-caracteres")
	r := chi.NewRouter()
	(&reservas.Manejador{Repo: repo, Servicio: srv}).Rutas(r, tokens)
	(&Pagos{Servicio: srv}).Rutas(r, tokens)
	return r, tokens, repo, srv
}

func TestCriterio8_HTTP_EfectivoVencimientoYConfirmacion(t *testing.T) {
	r, tokens, repo, srv := routerPagosPrueba()
	tokCliente, _ := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	tokAgente, _ := tokens.Emitir(sesion.Usuario{ID: 2, Nombre: "luis", Rol: sesion.RolAgente})

	ahora := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	srv.ConReloj(func() time.Time { return ahora })

	// 1. Cliente solicita pago en efectivo -> 201 por_confirmar
	req := httptest.NewRequest(http.MethodPost, "/reservas/1/pago", bytes.NewBufferString(`{"medio":"efectivo"}`))
	req.Header.Set("Authorization", "Bearer "+tokCliente)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperaba 201 al pedir pago efectivo, llegó %d: %s", w.Code, w.Body.String())
	}

	// 2. Cliente no puede confirmar -> 403
	reqConfCli := httptest.NewRequest(http.MethodPost, "/reservas/1/pago/confirmar", bytes.NewBufferString(`{}`))
	reqConfCli.Header.Set("Authorization", "Bearer "+tokCliente)
	wCli := httptest.NewRecorder()
	r.ServeHTTP(wCli, reqConfCli)
	if wCli.Code != http.StatusForbidden {
		t.Fatalf("cliente debía recibir 403 al confirmar, llegó %d", wCli.Code)
	}

	// 3. Agente confirma sin comprobante -> 200 y reserva pagada
	reqConfAg := httptest.NewRequest(http.MethodPost, "/reservas/1/pago/confirmar", nil)
	reqConfAg.Header.Set("Authorization", "Bearer "+tokAgente)
	wAg := httptest.NewRecorder()
	r.ServeHTTP(wAg, reqConfAg)
	if wAg.Code != http.StatusOK {
		t.Fatalf("agente debía recibir 200 al confirmar efectivo, llegó %d: %s", wAg.Code, wAg.Body.String())
	}
	if repo.datos[1].Estado != reservas.EstadoPagada {
		t.Fatalf("reserva debía quedar pagada, quedó %s", repo.datos[1].Estado)
	}
}

func TestCriterio9_HTTP_ConfirmarTrasCancelarResponde409(t *testing.T) {
	r, tokens, repo, _ := routerPagosPrueba()
	tokCliente, _ := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	tokAgente, _ := tokens.Emitir(sesion.Usuario{ID: 2, Nombre: "luis", Rol: sesion.RolAgente})

	// 1. Crear pago en efectivo (por_confirmar)
	reqPago := httptest.NewRequest(http.MethodPost, "/reservas/1/pago", bytes.NewBufferString(`{"medio":"efectivo"}`))
	reqPago.Header.Set("Authorization", "Bearer "+tokCliente)
	wPago := httptest.NewRecorder()
	r.ServeHTTP(wPago, reqPago)
	if wPago.Code != http.StatusCreated {
		t.Fatalf("esperaba 201, llegó %d: %s", wPago.Code, wPago.Body.String())
	}

	// 2. Cancelar la reserva por PATCH /reservas/1
	reqCancel := httptest.NewRequest(http.MethodPatch, "/reservas/1", bytes.NewBufferString(`{"estado":"cancelada"}`))
	reqCancel.Header.Set("Authorization", "Bearer "+tokAgente)
	wCancel := httptest.NewRecorder()
	r.ServeHTTP(wCancel, reqCancel)
	if wCancel.Code != http.StatusOK {
		t.Fatalf("esperaba 200 al cancelar, llegó %d: %s", wCancel.Code, wCancel.Body.String())
	}

	// 3. Llega confirmación después de cancelar -> 409 Conflict y reserva sigue cancelada
	reqConf := httptest.NewRequest(http.MethodPost, "/reservas/1/pago/confirmar", bytes.NewBufferString(`{}`))
	reqConf.Header.Set("Authorization", "Bearer "+tokAgente)
	wConf := httptest.NewRecorder()
	r.ServeHTTP(wConf, reqConf)
	if wConf.Code != http.StatusConflict {
		t.Fatalf("esperaba 409 al confirmar tras cancelar, llegó %d: %s", wConf.Code, wConf.Body.String())
	}
	if repo.datos[1].Estado != "cancelada" {
		t.Fatalf("la reserva debía seguir cancelada, quedó %s", repo.datos[1].Estado)
	}

	// Verificar que GET /reservas/1/pago reporta estado anulado
	reqVer := httptest.NewRequest(http.MethodGet, "/reservas/1/pago", nil)
	reqVer.Header.Set("Authorization", "Bearer "+tokAgente)
	wVer := httptest.NewRecorder()
	r.ServeHTTP(wVer, reqVer)
	var sol reservas.SolicitudPago
	if err := json.Unmarshal(wVer.Body.Bytes(), &sol); err != nil {
		t.Fatal(err)
	}
	if sol.Estado != reservas.PagoAnulado {
		t.Fatalf("esperaba pago anulado, llegó %s", sol.Estado)
	}
}
