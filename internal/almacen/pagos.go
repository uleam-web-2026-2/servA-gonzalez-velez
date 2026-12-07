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
