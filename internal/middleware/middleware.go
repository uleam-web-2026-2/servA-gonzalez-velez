package middleware

import (
	"log"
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

// Registro escribe una línea por petición: método, ruta, estado y duración.
func Registro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabador{ResponseWriter: w, estado: http.StatusOK}
		next.ServeHTTP(g, r)
		log.Printf("%s %s → %d (%s)", r.Method, r.URL.RequestURI(), g.estado, time.Since(inicio))
	})
}

// Recuperacion atrapa un pánico y lo convierte en 500 con envoltura.
func Recuperacion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("PÁNICO en %s %s: %v", r.Method, r.URL.Path, p)
				respuesta.Error(w, http.StatusInternalServerError,
					"error_interno", "ocurrió un error inesperado")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
