package transporte

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/asistente"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

// Asistente expone POST /reservas/interpretar con sesión y límite por usuario.
type Asistente struct {
	Asistente *asistente.Asistente
	Limite    int
}

// Rutas registra la ruta del asistente con guardia de sesión y límite por usuario (<=20/hora).
func (m *Asistente) Rutas(r chi.Router, tokens *sesion.Tokens) {
	limite := m.Limite
	if limite <= 0 {
		limite = 10
	}
	porHora := httprate.Limit(limite, time.Hour,
		httprate.WithKeyFuncs(porUsuario),
		httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
			respuesta.Error(w, http.StatusTooManyRequests,
				"Usó el asistente demasiadas veces en la última hora. Puede seguir llenando el formulario a mano.")
		}),
	)
	r.With(tokens.Autenticar, porHora).Post("/reservas/interpretar", m.interpretar)
}

func porUsuario(r *http.Request) (string, error) {
	if s, ok := sesion.De(r); ok && s.Nombre != "" {
		return s.Nombre, nil
	}
	return r.RemoteAddr, nil
}

func (m *Asistente) interpretar(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Texto string `json:"texto"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	s, _ := sesion.De(r)
	inicio := time.Now()
	sug, err := m.Asistente.Interpretar(r.Context(), body.Texto)
	ms := time.Since(inicio).Milliseconds()

	if err != nil {
		switch {
		case errors.Is(err, asistente.ErrFraseInvalida), errors.Is(err, asistente.ErrNoEntendio):
			slog.Info("asistente_ia", "usuario", s.Nombre, "ms", ms, "resultado", "no_entendio")
			respuesta.Error(w, http.StatusUnprocessableEntity,
				"No entendimos la frase. Pruebe con algo como: «Quiero una camioneta del 12 al 15 de diciembre».")
		case errors.Is(err, asistente.ErrNoDisponible):
			slog.Warn("asistente_ia", "usuario", s.Nombre, "ms", ms, "resultado", "no_disponible", "detalle", err.Error())
			respuesta.Error(w, http.StatusServiceUnavailable,
				"El asistente no está disponible en este momento. Puede llenar el formulario a mano.")
		default:
			slog.Error("asistente_ia", "usuario", s.Nombre, "ms", ms, "resultado", "error")
			respuesta.Error(w, http.StatusInternalServerError, "no se pudo procesar la solicitud")
		}
		return
	}

	slog.Info("asistente_ia", "usuario", s.Nombre, "ms", ms, "resultado", "ok")
	respuesta.JSON(w, http.StatusOK, sug)
}
