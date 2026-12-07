package reservas

import (
	"errors"
	"testing"
)

type repoPagosFalso struct {
	solicitudes map[string]SolicitudPago
	mensajes    []PedidoCobro
}

func nuevoRepoPagosFalso() *repoPagosFalso {
	return &repoPagosFalso{solicitudes: map[string]SolicitudPago{}}
}

func (f *repoPagosFalso) PedirCobro(s *SolicitudPago, m PedidoCobro) error {
	s.ID = uint(len(f.solicitudes) + 1)
	f.solicitudes[s.Clave] = *s
	f.mensajes = append(f.mensajes, m)
	return nil
}

func (f *repoPagosFalso) UltimaSolicitud(reservaID uint) (SolicitudPago, error) {
	var ultima SolicitudPago
	encontrada := false
	for _, s := range f.solicitudes {
		if s.ReservaID == reservaID && (!encontrada || s.ID > ultima.ID) {
			ultima = s
			encontrada = true
		}
	}
	if !encontrada {
		return SolicitudPago{}, ErrSinPagos
	}
	return ultima, nil
}

func (f *repoPagosFalso) ResolverSolicitud(r CobroResuelto) (SolicitudPago, bool, error) {
	s, ok := f.solicitudes[r.Clave]
	if !ok {
		return SolicitudPago{}, false, ErrNoEncontrado
	}
	if s.Estado != PagoPendiente {
		return s, false, nil
	}
	s.Estado = r.Estado
	s.MontoCobrado = r.MontoCobrado
	s.Motivo = r.Motivo
	f.solicitudes[r.Clave] = s
	return s, true, nil
}

func TestPagarReservaConfirmadaDejaMensajeEnCola(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "confirmada", Total: 45.50, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosFalso()
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)

	sol, err := srv.Pagar(1, "ana", "4242 4242 4242 4242", "bienvenida10")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if sol.Estado != PagoPendiente || sol.Monto != 4550 || sol.Cupon != "BIENVENIDA10" {
		t.Fatalf("solicitud inesperada: %+v", sol)
	}
	if len(pagos.mensajes) != 1 || pagos.mensajes[0].Clave != sol.Clave {
		t.Fatalf("esperaba 1 mensaje en cola, hay %d", len(pagos.mensajes))
	}

	// Segundo pago en curso debe fallar con ErrPagoEnCurso
	if _, err := srv.Pagar(1, "ana", "4242 4242 4242 4242", ""); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("esperaba ErrPagoEnCurso, llegó %v", err)
	}
}

func TestPagarReservaAjenaDaErrNoEsSuya(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "confirmada", Total: 30, CreadoPor: "ana"},
	}}
	srv := NuevoServicio(repo)
	srv.CobrarCon(nuevoRepoPagosFalso())

	if _, err := srv.Pagar(1, "eva", "4242 4242 4242 4242", ""); !errors.Is(err, ErrNoEsSuya) {
		t.Fatalf("esperaba ErrNoEsSuya, llegó %v", err)
	}
}

func TestPatchAPagadaProhibido(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "confirmada", Total: 30, CreadoPor: "ana"},
	}}
	srv := NuevoServicio(repo)

	if _, err := srv.CambiarEstado(1, EstadoPagada); !errors.Is(err, ErrTransicion) {
		t.Fatalf("esperaba ErrTransicion al intentar pasar a pagada por PATCH, llegó %v", err)
	}
}

func TestCobroResueltoDosVecesAvisaUnaVez(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "confirmada", Total: 50, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosFalso()
	avisos := &avisadorFalso{}
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)
	srv.AvisarCon(avisos)

	sol, err := srv.Pagar(1, "ana", "4242 4242 4242 4242", "BIENVENIDA10")
	if err != nil {
		t.Fatal(err)
	}
	res := CobroResuelto{
		Clave:        sol.Clave,
		ReservaID:    1,
		Estado:       PagoAprobado,
		MontoCobrado: 4500,
	}
	for range 2 {
		if err := srv.ResolverPago(res); err != nil {
			t.Fatal(err)
		}
	}
	if repo.reservas[1].Estado != EstadoPagada {
		t.Fatalf("la reserva debía quedar pagada, quedó %s", repo.reservas[1].Estado)
	}
	if len(avisos.enviados) != 1 || avisos.enviados[0].aviso.Tipo != "pago_aprobado" {
		t.Fatalf("esperaba 1 aviso pago_aprobado, llegaron %+v", avisos.enviados)
	}
}
