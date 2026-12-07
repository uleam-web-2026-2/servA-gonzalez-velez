package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/respuesta"
)

// grabador envuelve al ResponseWriter para saber qué código escribió el handler.
type grabador struct {
	http.ResponseWriter
	estado int
}

func (g *grabador) WriteHeader(codigo int) {
	g.estado = codigo
	g.ResponseWriter.WriteHeader(codigo)
}

// Unwrap permite a http.ResponseController y a coder/websocket acceder al
// ResponseWriter original (http.Hijacker) para hacer el upgrade a WebSocket.
func (g *grabador) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
}

// Registro escribe una línea JSON con slog por petición: método, ruta (sin query), estado y duración.
func Registro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabador{ResponseWriter: w, estado: http.StatusOK}
		next.ServeHTTP(g, r)
		slog.Info("peticion",
			"metodo", r.Method,
			"ruta", r.URL.Path,
			"estado", g.estado,
			"ms", time.Since(inicio).Milliseconds(),
		)
	})
}

// Recuperacion atrapa un pánico y lo convierte en 500 con envoltura.
func Recuperacion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panico", "metodo", r.Method, "ruta", r.URL.Path, "error", p)
				respuesta.Error(w, http.StatusInternalServerError,
					"error_interno", "ocurrió un error inesperado")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
