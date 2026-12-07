package reservas

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"strings"
)

// CobrarCon conecta el repositorio de pagos al servicio.
func (s *Servicio) CobrarCon(p RepositorioPagos) { s.pagos = p }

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
	if !puedePasar(res.Estado, EstadoPagada) {
		return SolicitudPago{}, fmt.Errorf("%w: una reserva %s no se puede pagar", ErrTransicion, res.Estado)
	}
	ultima, err := s.pagos.UltimaSolicitud(id)
	if err == nil && ultima.Estado != PagoRechazado {
		return ultima, ErrPagoEnCurso
	}
	if err != nil && !errors.Is(err, ErrSinPagos) {
		return SolicitudPago{}, err
	}
	montoCentavos := int(math.Round(res.Total * 100))
	if montoCentavos <= 0 {
		return SolicitudPago{}, fmt.Errorf("%w: el monto de la reserva debe ser mayor a cero", ErrInvalido)
	}
	sol := SolicitudPago{
		ReservaID: id,
		Clave:     rand.Text(), // clave de idempotencia única por pago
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
	return s.pagos.UltimaSolicitud(id)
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
