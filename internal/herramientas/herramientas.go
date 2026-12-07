// Package herramientas es el servidor MCP: otra puerta al negocio de RentCar,
// igual que los manejadores HTTP. Llama al servicio y nunca a la base de datos.
package herramientas

import (
	"context"
	"errors"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

// ReservaDTO es la vista que devuelve el servidor MCP al asistente.
type ReservaDTO struct {
	ID          uint    `json:"id"`
	ClienteID   uint    `json:"cliente_id"`
	VehiculoID  uint    `json:"vehiculo_id"`
	FechaInicio string  `json:"fecha_inicio"`
	FechaFin    string  `json:"fecha_fin"`
	Total       float64 `json:"total"`
	Estado      string  `json:"estado"`
	CreadoPor   string  `json:"creado_por"`
}

func deReserva(r reservas.Reserva) ReservaDTO {
	return ReservaDTO{
		ID:          r.ID,
		ClienteID:   r.ClienteID,
		VehiculoID:  r.VehiculoID,
		FechaInicio: r.FechaInicio,
		FechaFin:    r.FechaFin,
		Total:       r.Total,
		Estado:      r.Estado,
		CreadoPor:   r.CreadoPor,
	}
}

type (
	FiltroReservas struct {
		Estado string `json:"estado,omitempty" jsonschema:"opcional: pendiente, confirmada, pagada, en_curso, finalizada o cancelada"`
	}
	ConID struct {
		ID uint `json:"id" jsonschema:"número identificador de la reserva"`
	}
	NuevaReserva struct {
		VehiculoID  uint    `json:"vehiculo_id" jsonschema:"ID del vehículo a reservar (1: Toyota Corolla, 2: Kia Rio, 3: Chevrolet Colorado)"`
		FechaInicio string  `json:"fecha_inicio" jsonschema:"fecha de inicio en formato YYYY-MM-DD"`
		FechaFin    string  `json:"fecha_fin" jsonschema:"fecha de fin en formato YYYY-MM-DD, posterior a fecha_inicio"`
		Total       float64 `json:"total" jsonschema:"monto total estimado del alquiler en dólares"`
	}
	CambioDeEstado struct {
		ID     uint   `json:"id" jsonschema:"número identificador de la reserva"`
		Estado string `json:"estado" jsonschema:"estado nuevo: confirmada, en_curso, finalizada o cancelada"`
	}
	ListaDeReservas struct {
		Reservas []ReservaDTO `json:"reservas"`
	}
)

// Nuevo arma el servidor MCP con las herramientas de RentCar.
// Quedan fuera borrar (acción destructiva irreversible) y pagar (datos de tarjeta).
func Nuevo(s *reservas.Servicio) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "rentcar", Version: "1.0.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_reservas",
		Description: "Lista las reservas que la persona puede ver: únicamente las suyas si es cliente, o todas si administra RentCar.",
	}, func(_ context.Context, req *mcp.CallToolRequest, in FiltroReservas) (*mcp.CallToolResult, ListaDeReservas, error) {
		q := quien(req)
		lista, err := s.ListarPara(q, in.Estado, 100, 0)
		salida := ListaDeReservas{Reservas: []ReservaDTO{}}
		for _, r := range lista {
			salida.Reservas = append(salida.Reservas, deReserva(r))
		}
		return nil, salida, registrar("mis_reservas", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_reserva",
		Description: "Muestra el detalle de una reserva por su número, si la persona tiene permiso para verla.",
	}, func(_ context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, ReservaDTO, error) {
		q := quien(req)
		r, err := s.VerPara(q, in.ID)
		return nil, deReserva(r), registrar("ver_reserva", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "crear_reserva",
		Description: "Crea una nueva reserva de vehículo a nombre de la persona autenticada. Queda en estado pendiente.",
	}, func(_ context.Context, req *mcp.CallToolRequest, in NuevaReserva) (*mcp.CallToolResult, ReservaDTO, error) {
		q := quien(req)
		r, err := s.CrearPor(q, reservas.Reserva{
			VehiculoID:  in.VehiculoID,
			FechaInicio: in.FechaInicio,
			FechaFin:    in.FechaFin,
			Total:       in.Total,
		})
		return nil, deReserva(r), registrar("crear_reserva", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "cancelar_mi_reserva",
		Description: "Cancela una reserva propia del usuario autenticado (si su estado permite cancelación) y avisa al negocio.",
	}, func(_ context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, ReservaDTO, error) {
		q := quien(req)
		r, err := s.CancelarPor(q, in.ID)
		return nil, deReserva(r), registrar("cancelar_mi_reserva", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "cambiar_estado",
		Description: "Cambia el estado administrativo de una reserva (confirmada, en_curso, finalizada o cancelada). Solo agentes de RentCar.",
	}, func(_ context.Context, req *mcp.CallToolRequest, in CambioDeEstado) (*mcp.CallToolResult, ReservaDTO, error) {
		q := quien(req)
		r, err := s.CambiarEstadoPor(q, in.ID, in.Estado)
		return nil, deReserva(r), registrar("cambiar_estado", q, err)
	})

	return srv
}

// quien extrae la identidad verificada por el guardia del token y la pasa al servicio.
func quien(req *mcp.CallToolRequest) reservas.Quien {
	if req == nil || req.Extra == nil || req.Extra.TokenInfo == nil {
		return reservas.Quien{}
	}
	s, _ := req.Extra.TokenInfo.Extra["sesion"].(sesion.Sesion)
	return reservas.Quien{Nombre: s.Nombre, Administra: s.Administra()}
}

// registrar escribe auditoría con log/slog (herramienta, usuario y resultado; nunca el token)
// y traduce los errores de negocio al mismo código HTTP que la API REST.
func registrar(herramienta string, q reservas.Quien, err error) error {
	resultado := "ok"
	if err != nil {
		resultado = err.Error()
	}
	slog.Info("mcp", "herramienta", herramienta, "usuario", q.Nombre, "resultado", resultado)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, reservas.ErrSinPermiso), errors.Is(err, reservas.ErrNoEsSuya):
		return errors.New("403: " + err.Error())
	case errors.Is(err, reservas.ErrNoEncontrado):
		return errors.New("404: " + err.Error())
	case errors.Is(err, reservas.ErrTransicion), errors.Is(err, reservas.ErrEstadoInvalido), errors.Is(err, reservas.ErrInvalido):
		return errors.New("422: " + err.Error())
	default:
		return errors.New("500: no se pudo completar la operación")
	}
}
