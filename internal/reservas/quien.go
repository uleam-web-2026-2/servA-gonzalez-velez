package reservas

import (
	"errors"
	"fmt"
)

// ErrSinPermiso indica que quien hace la petición no tiene permiso para esa operación.
var ErrSinPermiso = errors.New("no tiene permiso para realizar esta acción")

// Quien identifica al usuario en la capa de negocio sin depender de tokens ni HTTP.
type Quien struct {
	Nombre     string
	Administra bool // ve todas las reservas y puede cambiar su estado administrativo
}

// ListarPara devuelve todas las reservas si administra, o solo las suyas si es cliente.
func (s *Servicio) ListarPara(q Quien, estado string, limit, offset int) ([]Reserva, error) {
	if q.Administra {
		return s.repo.ListarReservas(estado, limit, offset)
	}
	return s.repo.ListarReservasDe(q.Nombre, estado, limit, offset)
}

// VerPara devuelve una reserva solo si pertenece a quien pide o si administra.
func (s *Servicio) VerPara(q Quien, id uint) (Reserva, error) {
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return Reserva{}, err
	}
	if !q.Administra && res.CreadoPor != "" && res.CreadoPor != q.Nombre {
		return Reserva{}, ErrNoEsSuya
	}
	return res, nil
}

// CrearPor crea una reserva a nombre de quien pide (sin importar quién diga el cuerpo).
func (s *Servicio) CrearPor(q Quien, r Reserva) (Reserva, error) {
	r.ID = 0
	r.Estado = "pendiente"
	if r.ClienteID == 0 {
		r.ClienteID = 1
	}
	if !q.Administra || r.CreadoPor == "" {
		r.CreadoPor = q.Nombre
	}
	if err := validarReserva(r); err != nil {
		return Reserva{}, fmt.Errorf("%w: %v", ErrInvalido, err)
	}
	if err := s.Crear(&r); err != nil {
		return Reserva{}, err
	}
	return r, nil
}

// CancelarPor permite al dueño de una reserva (o a un agente) cancelarla,
// avisando por WebSocket tanto al dueño como al negocio (agentes conectados).
func (s *Servicio) CancelarPor(q Quien, id uint) (Reserva, error) {
	res, err := s.repo.BuscarReserva(id)
	if err != nil {
		return Reserva{}, err
	}
	if !q.Administra && res.CreadoPor != q.Nombre {
		return Reserva{}, ErrNoEsSuya
	}
	if !puedePasar(res.Estado, "cancelada") {
		return Reserva{}, fmt.Errorf("%w: de %s no se puede pasar a cancelada", ErrTransicion, res.Estado)
	}
	res.Estado = "cancelada"
	if err := s.repo.GuardarReserva(&res); err != nil {
		return Reserva{}, err
	}
	s.anularPagoPorConfirmar(res.ID)
	if s.avisos != nil {
		av := Aviso{Tipo: "estado_cambiado", ID: res.ID, Estado: res.Estado}
		if res.CreadoPor != "" {
			s.avisos.Enviar(res.CreadoPor, av)
		}
		s.avisos.AvisarAlNegocio(av)
	}
	return res, nil
}

// CambiarEstadoPor aplica la regla de permiso en el negocio: solo quien administra cambia estados.
func (s *Servicio) CambiarEstadoPor(q Quien, id uint, nuevo string) (Reserva, error) {
	if !q.Administra {
		return Reserva{}, ErrSinPermiso
	}
	return s.CambiarEstado(id, nuevo)
}
