// Package asistente implementa la función de negocio asistida por IA:
// interpreta una frase del cliente para sugerir vehículo y fechas de reserva, sin guardar nada.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
)

// Modelo es lo único que el negocio conoce de la IA.
// Cada proveedor (Gemini, Groq) implementa esta interfaz como adaptador.
type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

var (
	ErrFraseInvalida = errors.New("la frase debe tener entre 3 y 300 caracteres")
	ErrNoEntendio    = errors.New("no se pudo interpretar la solicitud de reserva")
	ErrNoDisponible  = errors.New("el asistente de IA no está disponible")
)

// ecuador es la zona horaria fija (-05:00) para funcionar dentro de imágenes distroless sin tzdata.
var ecuador = time.FixedZone("Ecuador", -5*60*60)

// Sugerencia es el borrador de reserva que devuelve el asistente para que el usuario revise y confirme.
type Sugerencia struct {
	VehiculoID    uint    `json:"vehiculo_id"`
	FechaInicio   string  `json:"fecha_inicio"`
	FechaFin      string  `json:"fecha_fin"`
	TotalEstimado float64 `json:"total_estimado"`
}

// Asistente coordina el llamado al modelo con tiempo límite y validación de reglas de RentCar.
type Asistente struct {
	modelo    Modelo
	vehiculos func() ([]reservas.Vehiculo, error)
	espera    time.Duration
	ahora     func() time.Time
}

// Nuevo crea un Asistente con tiempo límite acotado.
func Nuevo(modelo Modelo, listarVehiculos func() ([]reservas.Vehiculo, error), espera time.Duration) *Asistente {
	if espera <= 0 {
		espera = 4 * time.Second
	}
	return &Asistente{
		modelo:    modelo,
		vehiculos: listarVehiculos,
		espera:    espera,
		ahora:     func() time.Time { return time.Now().In(ecuador) },
	}
}

// Interpretar traduce una frase libre en una sugerencia válida de reserva de vehículo.
func (a *Asistente) Interpretar(ctx context.Context, frase string) (Sugerencia, error) {
	frase = strings.TrimSpace(frase)
	if len([]rune(frase)) < 3 || len([]rune(frase)) > 300 {
		return Sugerencia{}, ErrFraseInvalida
	}

	lista, err := a.vehiculos()
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: no se pudo leer el catálogo", ErrNoDisponible)
	}
	ahora := a.ahora().In(ecuador)

	ctxLim, cancelar := context.WithTimeout(ctx, a.espera)
	defer cancelar()

	texto, err := a.modelo.Completar(ctxLim, instrucciones(lista, ahora), frase)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return leerYValidar(texto, lista, ahora)
}

func instrucciones(vehiculos []reservas.Vehiculo, ahora time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Eres el asistente de RentCar. Hoy es %s (%s) en Ecuador (UTC-5).\n",
		ahora.Format("2006-01-02"), ahora.Weekday().String())
	b.WriteString("Vehículos disponibles:\n")
	for _, v := range vehiculos {
		fmt.Fprintf(&b, "- id=%d: %s %s (tipo=%s, precio_dia=%.2f, estado=%s)\n",
			v.ID, v.Marca, v.Modelo, v.Tipo, v.PrecioDia, v.EstadoFlota)
	}
	b.WriteString(`Responde ÚNICAMENTE con un objeto JSON válido con esta forma exacta:
{"entendido": true, "vehiculo_id": 1, "fecha_inicio": "YYYY-MM-DD", "fecha_fin": "YYYY-MM-DD"}
Si la frase no es una solicitud de alquiler de vehículo, responde {"entendido": false}.
Reglas: fecha_inicio debe ser hoy o posterior, fecha_fin debe ser posterior a fecha_inicio (máximo 30 días), y vehiculo_id debe ser uno de los IDs de la lista.`)
	return b.String()
}

func leerYValidar(texto string, vehiculos []reservas.Vehiculo, ahora time.Time) (Sugerencia, error) {
	texto = strings.TrimSpace(texto)
	texto = strings.TrimPrefix(texto, "```json")
	texto = strings.TrimPrefix(texto, "```")
	texto = strings.TrimSuffix(texto, "```")
	texto = strings.TrimSpace(texto)

	var resp struct {
		Entendido   bool   `json:"entendido"`
		VehiculoID  uint   `json:"vehiculo_id"`
		FechaInicio string `json:"fecha_inicio"`
		FechaFin    string `json:"fecha_fin"`
	}
	if err := json.Unmarshal([]byte(texto), &resp); err != nil || !resp.Entendido {
		return Sugerencia{}, ErrNoEntendio
	}

	var elegido *reservas.Vehiculo
	for i := range vehiculos {
		if vehiculos[i].ID == resp.VehiculoID {
			elegido = &vehiculos[i]
			break
		}
	}
	if elegido == nil {
		return Sugerencia{}, ErrNoEntendio
	}

	inicio, errI := time.ParseInLocation("2006-01-02", resp.FechaInicio, ecuador)
	fin, errF := time.ParseInLocation("2006-01-02", resp.FechaFin, ecuador)
	if errI != nil || errF != nil {
		return Sugerencia{}, ErrNoEntendio
	}
	hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ecuador)
	if inicio.Before(hoy) || !fin.After(inicio) {
		return Sugerencia{}, ErrNoEntendio
	}
	dias := int(fin.Sub(inicio).Hours() / 24)
	if dias < 1 || dias > 30 {
		return Sugerencia{}, ErrNoEntendio
	}

	return Sugerencia{
		VehiculoID:    elegido.ID,
		FechaInicio:   resp.FechaInicio,
		FechaFin:      resp.FechaFin,
		TotalEstimado: float64(dias) * elegido.PrecioDia,
	}, nil
}
