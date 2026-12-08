package reservas

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	duracionEfectivo = 2 * time.Hour
	duracionDeUna    = 24 * time.Hour
)

// CobrarCon conecta el repositorio de pagos al servicio.
func (s *Servicio) CobrarCon(p RepositorioPagos) { s.pagos = p }

func (s *Servicio) pagosDirectos() (RepositorioPagosDirectos, bool) {
	if s.pagos == nil {
		return nil, false
	}
	pd, ok := s.pagos.(RepositorioPagosDirectos)
	return pd, ok
}

func (s *Servicio) anularPagoPorConfirmar(reservaID uint) {
	if pd, ok := s.pagosDirectos(); ok {
		_, _ = pd.AnularPorConfirmar(reservaID)
	}
}

func (s *Servicio) estaVencida(sol SolicitudPago) bool {
	return sol.Estado == PagoPorConfirmar && sol.VenceEn != nil && !s.ahoraActual().Before(*sol.VenceEn)
}

func (s *Servicio) verificarDisponibilidadPago(id uint, res Reserva) (SolicitudPago, error) {
	if res.Estado == EstadoPagada {
		return SolicitudPago{}, fmt.Errorf("%w: %w", ErrPagoEnCurso, ErrYaPagada)
	}
	if !puedePasar(res.Estado, EstadoPagada) {
		return SolicitudPago{}, fmt.Errorf("%w: una reserva %s no se puede pagar", ErrTransicion, res.Estado)
	}
	ultima, err := s.pagos.UltimaSolicitud(id)
	if err != nil {
		if errors.Is(err, ErrSinPagos) {
			return SolicitudPago{}, nil
		}
		return SolicitudPago{}, err
	}
	if s.estaVencida(ultima) {
		if pd, ok := s.pagosDirectos(); ok {
			_ = pd.MarcarVencida(ultima.ID)
		}
		return SolicitudPago{}, nil
	}
	switch ultima.Estado {
	case PagoRechazado, PagoVencido, PagoAnulado:
		return SolicitudPago{}, nil
	case PagoAprobado:
		return ultima, fmt.Errorf("%w: %w", ErrPagoEnCurso, ErrYaPagada)
	default:
		return ultima, ErrPagoEnCurso
	}
}

// Pagar pide el cobro de una reserva y responde enseguida, sin esperar a pagos:
// la solicitud queda pendiente y el mensaje cobro_pedido se deja en la cola.
func (s *Servicio) Pagar(id uint, quien, tarjeta, cupon string) (SolicitudPago, error) {
	if s.pagos == nil {
		return SolicitudPago{}, errors.New("el servicio de pagos no está configurado")
	}
	tarjeta = strings.ReplaceAll(tarjeta, " ", "")
	if len(tarjeta) != 16 || strings.Trim(tarjeta, "0123456789") != "" {
		return SolicitudPago{}, fmt.Errorf("%w: la tarjeta tiene 16 dígitos", ErrInvalido)
	}
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if res.CreadoPor != "" && res.CreadoPor != quien {
		return SolicitudPago{}, ErrNoEsSuya
	}
	if ultima, err := s.verificarDisponibilidadPago(id, res); err != nil {
		return ultima, err
	}
	montoCentavos := int(math.Round(res.Total * 100))
	if montoCentavos <= 0 {
		return SolicitudPago{}, fmt.Errorf("%w: el monto de la reserva debe ser mayor a cero", ErrInvalido)
	}
	sol := SolicitudPago{
		ReservaID: id,
		Clave:     rand.Text(), // clave de idempotencia única por pago
		Medio:     MedioTarjeta,
		Monto:     montoCentavos,
		Cupon:     strings.ToUpper(strings.TrimSpace(cupon)),
		Estado:    PagoPendiente,
	}
	msj := PedidoCobro{
		Clave:     sol.Clave,
		ReservaID: id,
		Monto:     sol.Monto,
		Cupon:     sol.Cupon,
		Tarjeta:   tarjeta,
	}
	if err := s.pagos.PedirCobro(&sol, msj); err != nil {
		return SolicitudPago{}, err
	}
	return sol, nil
}

// PagarEnEfectivo registra una intención de pago en efectivo en el local.
// Queda en estado por_confirmar, vence a las 2 horas y no cambia el estado de la reserva todavía.
func (s *Servicio) PagarEnEfectivo(id uint, quien string, administra bool) (SolicitudPago, error) {
	pd, ok := s.pagosDirectos()
	if !ok {
		return SolicitudPago{}, errors.New("el servicio de pagos directos no está configurado")
	}
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !administra && res.CreadoPor != "" && res.CreadoPor != quien {
		return SolicitudPago{}, ErrNoEsSuya
	}
	if ultima, err := s.verificarDisponibilidadPago(id, res); err != nil {
		return ultima, err
	}
	montoCentavos := int(math.Round(res.Total * 100))
	if montoCentavos <= 0 {
		return SolicitudPago{}, fmt.Errorf("%w: el monto de la reserva debe ser mayor a cero", ErrInvalido)
	}
	ahora := s.ahoraActual()
	vence := ahora.Add(duracionEfectivo)
	sol := SolicitudPago{
		ReservaID: id,
		Clave:     rand.Text(),
		Medio:     MedioEfectivo,
		Monto:     montoCentavos,
		Estado:    PagoPorConfirmar,
		VenceEn:   &vence,
		CreadaEn:  ahora,
	}
	if err := pd.CrearSolicitudDirecta(&sol); err != nil {
		return SolicitudPago{}, err
	}
	return sol, nil
}

// PagarConDeUna registra una intención de pago simulado con DeUna dentro de la API principal.
// Responde con una referencia única, queda en estado por_confirmar, vence a las 24 horas
// y no cambia el estado de la reserva todavía.
func (s *Servicio) PagarConDeUna(id uint, quien string, administra bool) (SolicitudPago, error) {
	pd, ok := s.pagosDirectos()
	if !ok {
		return SolicitudPago{}, errors.New("el servicio de pagos directos no está configurado")
	}
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !administra && res.CreadoPor != "" && res.CreadoPor != quien {
		return SolicitudPago{}, ErrNoEsSuya
	}
	if ultima, err := s.verificarDisponibilidadPago(id, res); err != nil {
		return ultima, err
	}
	montoCentavos := int(math.Round(res.Total * 100))
	if montoCentavos <= 0 {
		return SolicitudPago{}, fmt.Errorf("%w: el monto de la reserva debe ser mayor a cero", ErrInvalido)
	}
	ahora := s.ahoraActual()
	vence := ahora.Add(duracionDeUna)
	clave := rand.Text()
	referencia := fmt.Sprintf("DEUNA-%d-%s", id, strings.ToUpper(clave[:8]))
	sol := SolicitudPago{
		ReservaID:  id,
		Clave:      clave,
		Medio:      MedioDeUna,
		Referencia: referencia,
		Monto:      montoCentavos,
		Estado:     PagoPorConfirmar,
		VenceEn:    &vence,
		CreadaEn:   ahora,
	}
	if err := pd.CrearSolicitudDirecta(&sol); err != nil {
		return SolicitudPago{}, err
	}
	return sol, nil
}

// ConfirmarPago permite al rol del negocio confirmar un pago que esté por_confirmar.
// En DeUna exige número de comprobante; en efectivo no requiere comprobante.
// Si la reserva fue cancelada o el pago anulado/vencido, devuelve error de conflicto.
func (s *Servicio) ConfirmarPago(id uint, q Quien, comprobante string) (SolicitudPago, error) {
	if !q.Administra {
		return SolicitudPago{}, ErrSinPermiso
	}
	pd, ok := s.pagosDirectos()
	if !ok {
		return SolicitudPago{}, errors.New("el servicio de pagos directos no está configurado")
	}
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	ultima, err := s.pagos.UltimaSolicitud(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if res.Estado == "cancelada" {
		if ultima.Estado == PagoPorConfirmar {
			_, _ = pd.AnularPorConfirmar(id)
		}
		return SolicitudPago{}, ErrReservaCancelada
	}
	switch ultima.Estado {
	case PagoAnulado:
		return SolicitudPago{}, ErrPagoAnulado
	case PagoVencido:
		return SolicitudPago{}, ErrPagoVencido
	case PagoPorConfirmar:
		if s.estaVencida(ultima) {
			_ = pd.MarcarVencida(ultima.ID)
			return SolicitudPago{}, ErrPagoVencido
		}
	default:
		return SolicitudPago{}, ErrNoConfirmable
	}
	comprobante = strings.TrimSpace(comprobante)
	if ultima.Medio == MedioDeUna && comprobante == "" {
		return SolicitudPago{}, fmt.Errorf("%w: el número de comprobante es obligatorio para confirmar un pago DeUna", ErrInvalido)
	}
	if !puedePasar(res.Estado, EstadoPagada) {
		return SolicitudPago{}, fmt.Errorf("%w: una reserva %s no se puede confirmar", ErrTransicion, res.Estado)
	}
	sol, cambio, err := pd.ConfirmarSolicitud(ultima.ID, comprobante, ultima.Monto)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !cambio {
		return SolicitudPago{}, ErrNoConfirmable
	}
	res.Estado = EstadoPagada
	if err := s.repo.GuardarReserva(&res); err != nil {
		return SolicitudPago{}, err
	}
	if s.avisos != nil {
		av := Aviso{Tipo: "pago_aprobado", ID: res.ID, Estado: res.Estado}
		if res.CreadoPor != "" {
			s.avisos.Enviar(res.CreadoPor, av)
		}
		s.avisos.AvisarAlNegocio(av)
	}
	return sol, nil
}

// VerPago devuelve la última solicitud de pago de una reserva suya (o cualquiera si administra).
func (s *Servicio) VerPago(id uint, quien string, administra bool) (SolicitudPago, error) {
	if s.pagos == nil {
		return SolicitudPago{}, errors.New("el servicio de pagos no está configurado")
	}
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !administra && res.CreadoPor != "" && res.CreadoPor != quien {
		return SolicitudPago{}, ErrNoEsSuya
	}
	sol, err := s.pagos.UltimaSolicitud(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if s.estaVencida(sol) {
		if pd, ok := s.pagosDirectos(); ok {
			_ = pd.MarcarVencida(sol.ID)
		}
		sol.Estado = PagoVencido
	}
	return sol, nil
}

// ResolverPago atiende el mensaje cobro_resuelto de la cola.
// Es idempotente: si el mensaje llega dos veces, la segunda no cambia nada ni vuelve a avisar.
func (s *Servicio) ResolverPago(m CobroResuelto) error {
	if s.pagos == nil {
		return errors.New("el servicio de pagos no está configurado")
	}
	sol, cambio, err := s.pagos.ResolverSolicitud(m)
	if err != nil || !cambio {
		return err
	}
	res, err := s.repo.BuscarReserva(sol.ReservaID)
	if err != nil {
		return err
	}
	tipo := "pago_rechazado"
	if m.Estado == PagoAprobado {
		tipo = "pago_aprobado"
		if puedePasar(res.Estado, EstadoPagada) {
			res.Estado = EstadoPagada
			if err := s.repo.GuardarReserva(&res); err != nil {
				return err
			}
		}
		if sol.Cupon != "" && s.embudo != nil && res.CreadoPor != "" {
			s.embudo(res.CreadoPor)
		}
	}
	if s.avisos != nil {
		av := Aviso{Tipo: tipo, ID: res.ID, Estado: res.Estado}
		if res.CreadoPor != "" {
			s.avisos.Enviar(res.CreadoPor, av)
		}
		s.avisos.AvisarAlNegocio(av)
	}
	return nil
}
