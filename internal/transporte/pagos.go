package transporte

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/cola"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

// Pagos expone las rutas HTTP para pedir y consultar el pago de una reserva.
type Pagos struct {
	Servicio *reservas.Servicio
}

// Rutas registra POST /reservas/{id}/pago y GET /reservas/{id}/pago con sesión.
func (p *Pagos) Rutas(r chi.Router, tokens *sesion.Tokens) {
	conSesion := r.With(tokens.Autenticar)
	conSesion.Post("/reservas/{id}/pago", p.pagar)
	conSesion.Get("/reservas/{id}/pago", p.verPago)
}

func (p *Pagos) pagar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "el id debe ser un número entero positivo")
		return
	}
	var body struct {
		Tarjeta string `json:"tarjeta"`
		Cupon   string `json:"cupon"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	s, ok := sesion.De(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sesión requerida")
		return
	}
	sol, err := p.Servicio.Pagar(uint(id), s.Nombre, body.Tarjeta, body.Cupon)
	if err != nil {
		responderErrorPago(w, err)
		return
	}
	respuesta.JSON(w, http.StatusAccepted, sol)
}

func (p *Pagos) verPago(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "el id debe ser un número entero positivo")
		return
	}
	s, ok := sesion.De(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sesión requerida")
		return
	}
	sol, err := p.Servicio.VerPago(uint(id), s.Nombre, s.Rol == sesion.RolAgente)
	if err != nil {
		responderErrorPago(w, err)
		return
	}
	respuesta.JSON(w, http.StatusOK, sol)
}

func responderErrorPago(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, reservas.ErrInvalido):
		respuesta.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, reservas.ErrNoEsSuya):
		respuesta.Error(w, http.StatusForbidden, "no tiene permiso sobre esta reserva")
	case errors.Is(err, reservas.ErrNoEncontrado), errors.Is(err, reservas.ErrSinPagos):
		respuesta.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, reservas.ErrPagoEnCurso):
		respuesta.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, reservas.ErrTransicion):
		respuesta.Error(w, http.StatusUnprocessableEntity, err.Error())
	default:
		respuesta.Error(w, http.StatusInternalServerError, "no se pudo procesar la solicitud de pago")
	}
}

// AtenderCobros es la puerta de la cola para el tema cobro_resuelto.
func AtenderCobros(s *reservas.Servicio) cola.Atender {
	return func(_ context.Context, cuerpo []byte) error {
		var m reservas.CobroResuelto
		if err := json.Unmarshal(cuerpo, &m); err != nil {
			slog.Warn("cobro_resuelto descartado", "motivo", "JSON roto")
			return nil
		}
		err := s.ResolverPago(m)
		if errors.Is(err, reservas.ErrNoEncontrado) {
			slog.Warn("cobro_resuelto descartado", "clave", m.Clave, "motivo", "solicitud desconocida")
			return nil
		}
		if err == nil {
			slog.Info("cobro_resuelto atendido", "reserva_id", m.ReservaID, "estado", m.Estado)
		}
		return err
	}
}
