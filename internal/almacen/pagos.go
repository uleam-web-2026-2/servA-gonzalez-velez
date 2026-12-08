package almacen

import (
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
)

// Pagos guarda las solicitudes de pago de la API y publica los pedidos en cola.mensajes
// dentro de la misma transacción. Nunca lee ni escribe las tablas del microservicio pagos/.
type Pagos struct {
	DB *gorm.DB
}

var _ reservas.RepositorioPagos = (*Pagos)(nil)
var _ reservas.RepositorioPagosDirectos = (*Pagos)(nil)

// PedirCobro guarda SolicitudPago y deja el mensaje cobro_pedido en cola.mensajes
// en una sola transacción (patrón Transactional Outbox).
func (a *Pagos) PedirCobro(s *reservas.SolicitudPago, m reservas.PedidoCobro) error {
	cuerpo, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		return tx.Exec(
			"INSERT INTO cola.mensajes (tema, cuerpo) VALUES (?, ?)",
			reservas.TemaCobroPedido,
			string(cuerpo),
		).Error
	})
}

// UltimaSolicitud devuelve la solicitud de pago más reciente de una reserva.
func (a *Pagos) UltimaSolicitud(reservaID uint) (reservas.SolicitudPago, error) {
	var s reservas.SolicitudPago
	err := a.DB.Where("reserva_id = ?", reservaID).Order("id DESC").First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return reservas.SolicitudPago{}, reservas.ErrSinPagos
	}
	return s, err
}

// ResolverSolicitud actualiza la solicitud solo si sigue pendiente (idempotente).
func (a *Pagos) ResolverSolicitud(r reservas.CobroResuelto) (reservas.SolicitudPago, bool, error) {
	res := a.DB.Model(&reservas.SolicitudPago{}).
		Where("clave = ? AND estado = ?", r.Clave, reservas.PagoPendiente).
		Updates(map[string]any{
			"estado":        r.Estado,
			"monto_cobrado": r.MontoCobrado,
			"motivo":        r.Motivo,
		})
	if res.Error != nil {
		return reservas.SolicitudPago{}, false, res.Error
	}
	var s reservas.SolicitudPago
	err := a.DB.Where("clave = ?", r.Clave).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return reservas.SolicitudPago{}, false, reservas.ErrNoEncontrado
	}
	if err != nil {
		return reservas.SolicitudPago{}, false, err
	}
	return s, res.RowsAffected > 0, nil
}

// CrearSolicitudDirecta persiste una solicitud de pago simulado en la API principal sin usar la cola.
func (a *Pagos) CrearSolicitudDirecta(s *reservas.SolicitudPago) error {
	return a.DB.Create(s).Error
}

// ConfirmarSolicitud aprueba una solicitud en estado por_confirmar de forma atómica.
func (a *Pagos) ConfirmarSolicitud(id uint, comprobante string, montoCobrado int) (reservas.SolicitudPago, bool, error) {
	res := a.DB.Model(&reservas.SolicitudPago{}).
		Where("id = ? AND estado = ?", id, reservas.PagoPorConfirmar).
		Updates(map[string]any{
			"estado":        reservas.PagoAprobado,
			"comprobante":   comprobante,
			"monto_cobrado": montoCobrado,
		})
	if res.Error != nil {
		return reservas.SolicitudPago{}, false, res.Error
	}
	var s reservas.SolicitudPago
	err := a.DB.First(&s, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return reservas.SolicitudPago{}, false, reservas.ErrNoEncontrado
	}
	if err != nil {
		return reservas.SolicitudPago{}, false, err
	}
	return s, res.RowsAffected > 0, nil
}

// MarcarVencida actualiza una solicitud por_confirmar a estado vencido.
func (a *Pagos) MarcarVencida(id uint) error {
	return a.DB.Model(&reservas.SolicitudPago{}).
		Where("id = ? AND estado = ?", id, reservas.PagoPorConfirmar).
		Update("estado", reservas.PagoVencido).Error
}

// AnularPorConfirmar anula todas las solicitudes en estado por_confirmar de una reserva cancelada.
func (a *Pagos) AnularPorConfirmar(reservaID uint) (int64, error) {
	res := a.DB.Model(&reservas.SolicitudPago{}).
		Where("reserva_id = ? AND estado = ?", reservaID, reservas.PagoPorConfirmar).
		Update("estado", reservas.PagoAnulado)
	return res.RowsAffected, res.Error
}

// ListarSolicitudesPago devuelve todas las solicitudes de pago ordenadas por ID para reportes.
func (a *Pagos) ListarSolicitudesPago() ([]reservas.SolicitudPago, error) {
	var lista []reservas.SolicitudPago
	err := a.DB.Order("id ASC").Find(&lista).Error
	return lista, err
}
