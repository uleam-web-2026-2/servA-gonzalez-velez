package reservas

import (
	"errors"
	"time"
)

// EstadoPagada es el estado de la reserva cuando su pago se aprobó.
const EstadoPagada = "pagada"

// Los estados de una solicitud de pago, como los ve el cliente.
const (
	PagoPendiente    = "pendiente"     // en la cola, o pagos no ha respondido
	PagoPorConfirmar = "por_confirmar" // esperando confirmación manual del negocio
	PagoAprobado     = "aprobado"
	PagoRechazado    = "rechazado"
	PagoVencido      = "vencido"
	PagoAnulado      = "anulado"
)

// Medios de pago soportados por la API principal.
const (
	MedioTarjeta  = "tarjeta"
	MedioEfectivo = "efectivo"
	MedioDeUna    = "deuna"
)

var (
	ErrNoEsSuya         = errors.New("la reserva no es suya")
	ErrPagoEnCurso      = errors.New("la reserva ya tiene un pago pendiente o aprobado")
	ErrSinPagos         = errors.New("la reserva no tiene pagos")
	ErrYaPagada         = errors.New("la reserva ya está pagada")
	ErrPagoVencido      = errors.New("el pago se venció")
	ErrPagoAnulado      = errors.New("el pago fue anulado")
	ErrReservaCancelada = errors.New("la reserva está cancelada")
	ErrNoConfirmable    = errors.New("no hay un pago por confirmar")
)

// SolicitudPago es lo que la API recuerda de cada cobro que pidió.
// Su tabla (solicitudes_pago) es de la API: pagos nunca la lee.
type SolicitudPago struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	ReservaID    uint       `gorm:"not null;index" json:"reserva_id"`
	Clave        string     `gorm:"uniqueIndex;not null" json:"-"` // clave de idempotencia
	Medio        string     `gorm:"not null;default:'tarjeta'" json:"medio"`
	Referencia   string     `gorm:"default:''" json:"referencia,omitempty"`
	Comprobante  string     `gorm:"default:''" json:"comprobante,omitempty"`
	Monto        int        `gorm:"not null" json:"monto"` // centavos, antes del cupón
	Cupon        string     `gorm:"default:''" json:"cupon"`
	Estado       string     `gorm:"not null" json:"estado"` // pendiente, por_confirmar, aprobado, rechazado, vencido o anulado
	MontoCobrado int        `gorm:"default:0" json:"monto_cobrado"`
	Motivo       string     `gorm:"default:''" json:"motivo"`
	VenceEn      *time.Time `json:"vence_en,omitempty"`
	CreadaEn     time.Time  `gorm:"autoCreateTime" json:"creada_en"`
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

// RepositorioPagosDirectos extiende opcionalmente el almacén de pagos para
// medios simulados dentro de la API principal (efectivo, etc.) sin alterar RepositorioPagos.
type RepositorioPagosDirectos interface {
	CrearSolicitudDirecta(s *SolicitudPago) error
	ConfirmarSolicitud(id uint, comprobante string, montoCobrado int) (SolicitudPago, bool, error)
	MarcarVencida(id uint) error
	AnularPorConfirmar(reservaID uint) (int64, error)
}
