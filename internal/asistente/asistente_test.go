package asistente

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
)

type modeloFalso struct {
	respuesta    string
	err          error
	demora       time.Duration
	ultimoPrompt string
}

func (m *modeloFalso) Completar(ctx context.Context, instrucciones, _ string) (string, error) {
	m.ultimoPrompt = instrucciones
	if m.demora > 0 {
		select {
		case <-time.After(m.demora):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return m.respuesta, m.err
}

func catalogoDePrueba() ([]reservas.Vehiculo, error) {
	return []reservas.Vehiculo{
		{ID: 1, Marca: "Toyota", Modelo: "Corolla", Tipo: "auto", PrecioDia: 45, EstadoFlota: "disponible"},
		{ID: 2, Marca: "Ford", Modelo: "Ranger", Tipo: "camioneta", PrecioDia: 70, EstadoFlota: "disponible"},
	}, nil
}

func TestInterpretarUnaFraseBuena(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido":true,"vehiculo_id":2,"fecha_inicio":"2026-12-10","fecha_fin":"2026-12-13"}`}
	a := Nuevo(m, catalogoDePrueba, time.Second)
	a.ahora = func() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, ecuador) }

	s, err := a.Interpretar(context.Background(), "Necesito una camioneta del 10 al 13 de diciembre")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if s.VehiculoID != 2 || s.FechaInicio != "2026-12-10" || s.FechaFin != "2026-12-13" || s.TotalEstimado != 210 {
		t.Fatalf("sugerencia inesperada: %+v", s)
	}
	if !strings.Contains(m.ultimoPrompt, "2026-12-07") || !strings.Contains(m.ultimoPrompt, "Ford Ranger") {
		t.Fatalf("las instrucciones no llevan la fecha ni los vehículos: %s", m.ultimoPrompt)
	}
}

func TestLoQueInventaElModeloNoPasa(t *testing.T) {
	casos := []string{
		"no soy json",
		`{"entendido":false}`,
		`{"entendido":true,"vehiculo_id":99,"fecha_inicio":"2026-12-10","fecha_fin":"2026-12-12"}`,
		`{"entendido":true,"vehiculo_id":1,"fecha_inicio":"2026-12-01","fecha_fin":"2026-12-05"}`,
		`{"entendido":true,"vehiculo_id":1,"fecha_inicio":"2026-12-10","fecha_fin":"2026-12-09"}`,
	}
	for _, c := range casos {
		a := Nuevo(&modeloFalso{respuesta: c}, catalogoDePrueba, time.Second)
		a.ahora = func() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, ecuador) }
		if _, err := a.Interpretar(context.Background(), "quiero un auto mañana"); !errors.Is(err, ErrNoEntendio) {
			t.Fatalf("caso %q: esperaba ErrNoEntendio, llegó %v", c, err)
		}
	}
}

func TestSiElModeloTardaSeCortaATiempo(t *testing.T) {
	m := &modeloFalso{demora: 5 * time.Second, respuesta: `{"entendido":true}`}
	a := Nuevo(m, catalogoDePrueba, 150*time.Millisecond)
	inicio := time.Now()

	_, err := a.Interpretar(context.Background(), "un auto para el viernes")
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("esperaba ErrNoDisponible, llegó %v", err)
	}
	if time.Since(inicio) > time.Second {
		t.Fatalf("tardó demasiado en cortar: %s", time.Since(inicio))
	}
}

func TestSiElModeloFallaNoEstaDisponible(t *testing.T) {
	m := &modeloFalso{err: errors.New("401 Invalid API Key")}
	a := Nuevo(m, catalogoDePrueba, time.Second)
	if _, err := a.Interpretar(context.Background(), "una camioneta para mañana"); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("esperaba ErrNoDisponible, llegó %v", err)
	}
}
