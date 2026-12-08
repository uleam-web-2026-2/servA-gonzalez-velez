package reservas

import (
	"errors"
	"testing"
	"time"
)

// repoPagosDirectosFalso extiende repoPagosFalso en memoria para probar pagos directos
// sin modificar ningún archivo *_test.go existente.
type repoPagosDirectosFalso struct {
	*repoPagosFalso
	porID map[uint]SolicitudPago
	seq   uint
}

func nuevoRepoPagosDirectosFalso() *repoPagosDirectosFalso {
	return &repoPagosDirectosFalso{
		repoPagosFalso: nuevoRepoPagosFalso(),
		porID:          map[uint]SolicitudPago{},
	}
}

func (f *repoPagosDirectosFalso) PedirCobro(s *SolicitudPago, m PedidoCobro) error {
	f.seq++
	s.ID = f.seq
	f.porID[s.ID] = *s
	f.solicitudes[s.Clave] = *s
	f.mensajes = append(f.mensajes, m)
	return nil
}

func (f *repoPagosDirectosFalso) CrearSolicitudDirecta(s *SolicitudPago) error {
	f.seq++
	s.ID = f.seq
	f.porID[s.ID] = *s
	f.solicitudes[s.Clave] = *s
	return nil
}

func (f *repoPagosDirectosFalso) ConfirmarSolicitud(id uint, comprobante string, montoCobrado int) (SolicitudPago, bool, error) {
	s, ok := f.porID[id]
	if !ok {
		return SolicitudPago{}, false, ErrNoEncontrado
	}
	if s.Estado != PagoPorConfirmar {
		return s, false, nil
	}
	s.Estado = PagoAprobado
	s.Comprobante = comprobante
	s.MontoCobrado = montoCobrado
	f.porID[id] = s
	f.solicitudes[s.Clave] = s
	return s, true, nil
}

func (f *repoPagosDirectosFalso) MarcarVencida(id uint) error {
	s, ok := f.porID[id]
	if !ok {
		return nil
	}
	if s.Estado == PagoPorConfirmar {
		s.Estado = PagoVencido
		f.porID[id] = s
		f.solicitudes[s.Clave] = s
	}
	return nil
}

func (f *repoPagosDirectosFalso) AnularPorConfirmar(reservaID uint) (int64, error) {
	var n int64
	for id, s := range f.porID {
		if s.ReservaID == reservaID && s.Estado == PagoPorConfirmar {
			s.Estado = PagoAnulado
			f.porID[id] = s
			f.solicitudes[s.Clave] = s
			n++
		}
	}
	return n, nil
}

func TestCriterio8_PagoEfectivoConfirmarSinComprobanteYNoRepagar(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "pendiente", Total: 80, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosDirectosFalso()
	avisos := &avisadorFalso{}
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)
	srv.AvisarCon(avisos)

	t0 := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	srv.ConReloj(func() time.Time { return t0 })

	sol, err := srv.PagarEnEfectivo(1, "ana", false)
	if err != nil {
		t.Fatalf("no se esperaba error al pagar en efectivo: %v", err)
	}
	if sol.Medio != MedioEfectivo || sol.Estado != PagoPorConfirmar {
		t.Fatalf("solicitud inesperada: %+v", sol)
	}
	if repo.reservas[1].Estado != "pendiente" {
		t.Fatalf("la reserva no debía cambiar aún, quedó %s", repo.reservas[1].Estado)
	}

	// Cliente no puede confirmar (solo rol del negocio)
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "ana", Administra: false}, ""); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("cliente no debería poder confirmar, llegó %v", err)
	}

	// Agente confirma sin número de comprobante
	conf, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, "")
	if err != nil {
		t.Fatalf("agente debía confirmar sin comprobante: %v", err)
	}
	if conf.Estado != PagoAprobado || conf.MontoCobrado != 8000 {
		t.Fatalf("confirmación inesperada: %+v", conf)
	}
	if repo.reservas[1].Estado != EstadoPagada {
		t.Fatalf("la reserva debía quedar pagada, quedó %s", repo.reservas[1].Estado)
	}
	if len(avisos.enviados) != 1 || avisos.enviados[0].aviso.Tipo != "pago_aprobado" {
		t.Fatalf("esperaba 1 aviso pago_aprobado, llegaron %+v", avisos.enviados)
	}

	// Criterio 4 aplicado a efectivo: ya pagada no se vuelve a pagar por ningún medio
	if _, err := srv.PagarEnEfectivo(1, "ana", false); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar pagar en efectivo otra vez, llegó %v", err)
	}
	if _, err := srv.Pagar(1, "ana", "4242 4242 4242 4242", ""); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar pagar con tarjeta tras efectivo, llegó %v", err)
	}
}

func TestCriterio8_PagoEfectivoVenceEn2HorasYQuedaLibre(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "confirmada", Total: 60, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosDirectosFalso()
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)

	ahora := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	srv.ConReloj(func() time.Time { return ahora })

	if _, err := srv.PagarEnEfectivo(1, "ana", false); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}

	// Avanzamos el reloj 2 horas y 1 minuto sin esperar tiempo real
	ahora = ahora.Add(2*time.Hour + time.Minute)

	// Confirmar un pago vencido debe fallar con ErrPagoVencido
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, ""); !errors.Is(err, ErrPagoVencido) {
		t.Fatalf("esperaba ErrPagoVencido tras 2 horas, llegó %v", err)
	}
	if repo.reservas[1].Estado != "confirmada" {
		t.Fatalf("la reserva no debía marcarse pagada, quedó %s", repo.reservas[1].Estado)
	}

	// Criterio 6 aplicado a efectivo: vencido deja la reserva libre para pagarse otra vez
	nuevo, err := srv.PagarEnEfectivo(1, "ana", false)
	if err != nil {
		t.Fatalf("la reserva debía quedar libre tras vencer, llegó %v", err)
	}
	if nuevo.Estado != PagoPorConfirmar {
		t.Fatalf("esperaba nuevo pago por_confirmar, llegó %+v", nuevo)
	}
}

func TestCriterio9_CancelarConPagoPorConfirmarAnulaElPago(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "pendiente", Total: 75, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosDirectosFalso()
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)

	if _, err := srv.PagarEnEfectivo(1, "ana", false); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}

	// Se cancela la reserva mientras el pago está por confirmar
	res, err := srv.CancelarPor(Quien{Nombre: "ana", Administra: false}, 1)
	if err != nil {
		t.Fatalf("no se esperaba error al cancelar: %v", err)
	}
	if res.Estado != "cancelada" {
		t.Fatalf("esperaba reserva cancelada, quedó %s", res.Estado)
	}

	// El pago quedó anulado
	sol, err := srv.VerPago(1, "luis", true)
	if err != nil {
		t.Fatalf("no se esperaba error al ver pago: %v", err)
	}
	if sol.Estado != PagoAnulado {
		t.Fatalf("esperaba pago anulado, quedó %s", sol.Estado)
	}

	// Si después intentan confirmar, falla y la reserva sigue cancelada
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, ""); !errors.Is(err, ErrReservaCancelada) && !errors.Is(err, ErrPagoAnulado) {
		t.Fatalf("esperaba error de reserva cancelada o pago anulado, llegó %v", err)
	}
	if repo.reservas[1].Estado != "cancelada" {
		t.Fatalf("la reserva debía seguir cancelada, quedó %s", repo.reservas[1].Estado)
	}
}
