package reservas

import (
	"errors"
	"time"
)

// EstadoPagada es el estado de la reserva cuando su pago se aprobó.
const EstadoPagada = "pagada"

// Los estados de una solicitud de pago, como los ve el cliente.
const (
	PagoPendiente = "pendiente" // en la cola, o pagos no ha respondido
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
)

var (
	ErrNoEsSuya    = errors.New("la reserva no es suya")
	ErrPagoEnCurso = errors.New("la reserva ya tiene un pago pendiente o aprobado")
	ErrSinPagos    = errors.New("la reserva no tiene pagos")
)

// SolicitudPago es lo que la API recuerda de cada cobro que pidió.
// Su tabla (solicitudes_pago) es de la API: pagos nunca la lee.
type SolicitudPago struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ReservaID    uint      `gorm:"not null;index" json:"reserva_id"`
	Clave        string    `gorm:"uniqueIndex;not null" json:"-"` // clave de idempotencia
	Monto        int       `gorm:"not null" json:"monto"`         // centavos, antes del cupón
	Cupon        string    `gorm:"default:''" json:"cupon"`
	Estado       string    `gorm:"not null" json:"estado"` // pendiente, aprobado o rechazado
	MontoCobrado int       `gorm:"default:0" json:"monto_cobrado"`
	Motivo       string    `gorm:"default:''" json:"motivo"`
	CreadaEn     time.Time `gorm:"autoCreateTime" json:"creada_en"`
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }

// PedidoCobro es el mensaje «cobro_pedido»: lo publica la API y lo consume pagos.
type PedidoCobro struct {
	Clave     string `json:"clave"`
	ReservaID uint   `json:"reserva_id"`
	Monto     int    `json:"monto"`
	Cupon     string `json:"cupon"`
	Tarjeta   string `json:"tarjeta"`
}

// CobroResuelto es el mensaje «cobro_resuelto»: lo publica pagos y lo consume la API.
type CobroResuelto struct {
	Clave        string `json:"clave"`
	ReservaID    uint   `json:"reserva_id"`
	Estado       string `json:"estado"` // aprobado o rechazado
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

// RepositorioPagos es lo que el servicio necesita para pedir y resolver cobros.
type RepositorioPagos interface {
	PedirCobro(s *SolicitudPago, m PedidoCobro) error
	UltimaSolicitud(reservaID uint) (SolicitudPago, error)
	ResolverSolicitud(r CobroResuelto) (SolicitudPago, bool, error)
}
