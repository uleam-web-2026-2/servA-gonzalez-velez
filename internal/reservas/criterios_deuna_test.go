package reservas

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCriterio2_SoloAgenteConfirmaDeUnaConComprobante(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "pendiente", Total: 120, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosDirectosFalso()
	avisos := &avisadorFalso{}
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)
	srv.AvisarCon(avisos)

	sol, err := srv.PagarConDeUna(1, "ana", false)
	if err != nil {
		t.Fatalf("no se esperaba error al pagar con DeUna: %v", err)
	}
	if sol.Medio != MedioDeUna || sol.Estado != PagoPorConfirmar || !strings.HasPrefix(sol.Referencia, "DEUNA-1-") {
		t.Fatalf("solicitud DeUna inesperada: %+v", sol)
	}
	if repo.reservas[1].Estado != "pendiente" {
		t.Fatalf("la reserva no debía cambiar de estado todavía, quedó %s", repo.reservas[1].Estado)
	}

	// Otro rol (cliente) no puede confirmar -> ErrSinPermiso (403)
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "ana", Administra: false}, "COMP-999"); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("cliente debía recibir ErrSinPermiso, llegó %v", err)
	}

	// Agente sin comprobante -> ErrInvalido
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, ""); !errors.Is(err, ErrInvalido) {
		t.Fatalf("DeUna sin comprobante debía devolver ErrInvalido, llegó %v", err)
	}

	// Agente con comprobante confirma -> pagada + aviso WebSocket
	conf, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, "COMP-12345")
	if err != nil {
		t.Fatalf("agente con comprobante debía confirmar: %v", err)
	}
	if conf.Estado != PagoAprobado || conf.Comprobante != "COMP-12345" || conf.MontoCobrado != 12000 {
		t.Fatalf("confirmación DeUna inesperada: %+v", conf)
	}
	if repo.reservas[1].Estado != EstadoPagada {
		t.Fatalf("la reserva debía pasar a pagada, quedó %s", repo.reservas[1].Estado)
	}
	if len(avisos.enviados) != 1 || avisos.enviados[0].aviso.Tipo != "pago_aprobado" {
		t.Fatalf("esperaba 1 aviso pago_aprobado por WebSocket, llegaron %+v", avisos.enviados)
	}
}

func TestCriterio4_ReservaYaPagadaNoSeVuelveAPagarPorNingunMedio(t *testing.T) {
	// Caso 1: pagada con DeUna -> no se vuelve a pagar con tarjeta, DeUna ni efectivo
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "confirmada", Total: 95, CreadoPor: "ana"},
		2: {ID: 2, Estado: "confirmada", Total: 50, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosDirectosFalso()
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)

	if _, err := srv.PagarConDeUna(1, "ana", false); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, "COMP-777"); err != nil {
		t.Fatal(err)
	}

	if _, err := srv.Pagar(1, "ana", "4242 4242 4242 4242", ""); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar tarjeta sobre reserva pagada con DeUna, llegó %v", err)
	}
	if _, err := srv.PagarConDeUna(1, "ana", false); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar DeUna otra vez, llegó %v", err)
	}
	if _, err := srv.PagarEnEfectivo(1, "ana", false); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar efectivo sobre reserva pagada con DeUna, llegó %v", err)
	}

	// Caso 2: pagada con tarjeta -> no se vuelve a pagar con DeUna ni efectivo
	solT, err := srv.Pagar(2, "ana", "4242 4242 4242 4242", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.ResolverPago(CobroResuelto{
		Clave:        solT.Clave,
		ReservaID:    2,
		Estado:       PagoAprobado,
		MontoCobrado: 5000,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.PagarConDeUna(2, "ana", false); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar DeUna tras tarjeta, llegó %v", err)
	}
	if _, err := srv.PagarEnEfectivo(2, "ana", false); !errors.Is(err, ErrYaPagada) {
		t.Fatalf("esperaba ErrYaPagada al intentar efectivo tras tarjeta, llegó %v", err)
	}
}

func TestCriterio5_PagoDeUnaSeVenceTras24HorasSinEsperar(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "pendiente", Total: 110, CreadoPor: "ana"},
	}}
	pagos := nuevoRepoPagosDirectosFalso()
	srv := NuevoServicio(repo)
	srv.CobrarCon(pagos)

	ahora := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	srv.ConReloj(func() time.Time { return ahora })

	sol1, err := srv.PagarConDeUna(1, "ana", false)
	if err != nil {
		t.Fatal(err)
	}

	// Avanzamos el reloj 24 horas y 1 minuto sin esperar 24h reales
	ahora = ahora.Add(24*time.Hour + time.Minute)

	// Confirmar debe fallar con ErrPagoVencido
	if _, err := srv.ConfirmarPago(1, Quien{Nombre: "luis", Administra: true}, "COMP-TARDE"); !errors.Is(err, ErrPagoVencido) {
		t.Fatalf("esperaba ErrPagoVencido tras 24h, llegó %v", err)
	}

	// Consultar el pago debe reflejar vencido
	visto, err := srv.VerPago(1, "ana", false)
	if err != nil {
		t.Fatal(err)
	}
	if visto.Estado != PagoVencido {
		t.Fatalf("esperaba estado vencido, quedó %s", visto.Estado)
	}

	// Criterio 6: la reserva queda libre para pagarse otra vez (DeUna o tarjeta)
	sol2, err := srv.PagarConDeUna(1, "ana", false)
	if err != nil {
		t.Fatalf("la reserva vencida debía poder pagarse de nuevo, llegó %v", err)
	}
	if sol2.Referencia == sol1.Referencia {
		t.Fatalf("el nuevo pago DeUna debía generar una referencia única distinta")
	}
}
