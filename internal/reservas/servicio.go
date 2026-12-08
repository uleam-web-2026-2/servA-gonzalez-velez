package reservas

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var (
	ErrEstadoInvalido = errors.New("estado no permitido")
	ErrTransicion     = errors.New("transición no permitida")
	ErrInvalido       = errors.New("datos inválidos")
)

var siguientes = map[string][]string{
	"pendiente":  {"confirmada", "pagada", "cancelada"}, // pagada solo se alcanza cuando se aprueba el pago
	"confirmada": {"pagada", "en_curso", "cancelada"},
	"pagada":     {"en_curso", "cancelada"}, // solo se alcanza cuando se aprueba el pago
	"en_curso":   {"finalizada"},
	"finalizada": {},
	"cancelada":  {},
}

func puedePasar(de, a string) bool {
	return de == a || slices.Contains(siguientes[de], a)
}

func validarReserva(reserva Reserva) error {
	if reserva.ClienteID == 0 {
		return errors.New("Debe indicar un ClienteID válido")
	}
	if reserva.VehiculoID == 0 {
		return errors.New("Debe indicar un VehiculoID válido")
	}
	inicio, errInicio := time.Parse("2006-01-02", reserva.FechaInicio)
	fin, errFin := time.Parse("2006-01-02", reserva.FechaFin)
	if errInicio != nil || errFin != nil {
		return errors.New("Las fechas deben tener formato YYYY-MM-DD")
	}
	if !fin.After(inicio) {
		return errors.New("La fecha de fin debe ser posterior a la de inicio")
	}
	if reserva.Total <= 0 {
		return errors.New("El total debe ser mayor que cero")
	}
	return nil
}

// Servicio concentra los casos de uso de reservas sin depender del transporte HTTP.
type Servicio struct {
	repo   Repositorio
	avisos Avisador
	pagos  RepositorioPagos
	embudo func(usuario string)
	ahora  func() time.Time
}

func NuevoServicio(repo Repositorio) *Servicio {
	return &Servicio{repo: repo}
}

// ConReloj permite fijar la hora actual en pruebas (ej. vencimientos sin esperar).
func (s *Servicio) ConReloj(fn func() time.Time) {
	s.ahora = fn
}

func (s *Servicio) ahoraActual() time.Time {
	if s.ahora != nil {
		return s.ahora()
	}
	return time.Now()
}

// RegistrarPagoConCuponEn conecta una función opcional para anotar en el embudo
// cuando un usuario completa un pago aprobado usando un cupón.
func (s *Servicio) RegistrarPagoConCuponEn(fn func(usuario string)) {
	s.embudo = fn
}

// ListarVehiculos expone el catálogo de vehículos desde la capa de negocio.
func (s *Servicio) ListarVehiculos() ([]Vehiculo, error) {
	return s.repo.ListarVehiculos()
}

// AvisarCon conecta un avisador opcional para notificar cambios de estado al dueño
// y nuevas reservas al negocio.
func (s *Servicio) AvisarCon(a Avisador) {
	s.avisos = a
}

// Crear persiste la reserva y, solo después de guardarla, avisa al negocio
// sin conocer el transporte ni el rol que administra.
func (s *Servicio) Crear(reserva *Reserva) error {
	if err := s.repo.CrearReserva(reserva); err != nil {
		return err
	}
	if s.avisos != nil {
		s.avisos.AvisarAlNegocio(Aviso{
			Tipo:   "reserva_nueva",
			ID:     reserva.ID,
			Estado: reserva.Estado,
		})
	}
	return nil
}

// CambiarEstado valida la transición, persiste el nuevo estado y solo después
// de guardar avisa al dueño de la reserva.
func (s *Servicio) CambiarEstado(id uint, nuevo string) (Reserva, error) {
	if !estadosValidos[nuevo] {
		return Reserva{}, fmt.Errorf("%w: %s", ErrEstadoInvalido, nuevo)
	}
	if nuevo == EstadoPagada {
		return Reserva{}, fmt.Errorf("%w: una reserva queda pagada solo cuando se aprueba su pago", ErrTransicion)
	}
	reserva, err := s.repo.BuscarReserva(id)
	if err != nil {
		return reserva, err
	}
	if !puedePasar(reserva.Estado, nuevo) {
		return reserva, fmt.Errorf("%w: de %s no se puede pasar a %s", ErrTransicion, reserva.Estado, nuevo)
	}
	reserva.Estado = nuevo
	if err := s.repo.GuardarReserva(&reserva); err != nil {
		return reserva, err
	}
	if nuevo == "cancelada" {
		s.anularPagoPorConfirmar(reserva.ID)
	}
	// Después de guardar: no se avisa de algo que no quedó en la base.
	// Se le avisa al dueño de la reserva, y a nadie más.
	if s.avisos != nil && reserva.CreadoPor != "" {
		s.avisos.Enviar(reserva.CreadoPor, Aviso{
			Tipo:   "estado_cambiado",
			ID:     reserva.ID,
			Estado: reserva.Estado,
		})
	}
	return reserva, nil
}
