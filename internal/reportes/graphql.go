// Package reportes expone los reportes de negocio por GraphQL (/graphql)
// con control de rol (solo agente) y límite de profundidad para evitar consultas anidadas abusivas.
package reportes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"github.com/go-chi/chi/v5"
	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

// MaxProfundidad es el límite máximo de niveles de anidamiento permitidos en una consulta GraphQL (<= 8).
const MaxProfundidad = 5

// FuenteDeDatos abstrae las lecturas que necesitan los reportes sin acoplarse a SQL ni GORM.
type FuenteDeDatos interface {
	ListarReservas(estado string, limite, desplazamiento int) ([]reservas.Reserva, error)
	ListarVehiculos() ([]reservas.Vehiculo, error)
}

// FuentePagos permite consultar las solicitudes de pago para distinguir medios de pago en reportes.
type FuentePagos interface {
	ListarSolicitudesPago() ([]reservas.SolicitudPago, error)
}

type reporteEstado struct {
	Estado   string  `json:"estado"`
	Cantidad int     `json:"cantidad"`
	Total    float64 `json:"total"`
}

type reporteMedioPago struct {
	Medio        string  `json:"medio"`
	Cantidad     int     `json:"cantidad"`
	Aprobados    int     `json:"aprobados"`
	PorConfirmar int     `json:"porConfirmar"`
	Vencidos     int     `json:"vencidos"`
	Anulados     int     `json:"anulados"`
	Total        float64 `json:"total"`
}

type reporteVehiculo struct {
	VehiculoID       int              `json:"vehiculoId"`
	Marca            string           `json:"marca"`
	Modelo           string           `json:"modelo"`
	Tipo             string           `json:"tipo"`
	CantidadReservas int              `json:"cantidadReservas"`
	IngresosTotales  float64          `json:"ingresosTotales"`
	Reservas         []reservaResumen `json:"reservas"`
}

type reservaResumen struct {
	ID          int              `json:"id"`
	Estado      string           `json:"estado"`
	FechaInicio string           `json:"fechaInicio"`
	FechaFin    string           `json:"fechaFin"`
	Total       float64          `json:"total"`
	MedioPago   string           `json:"medioPago"`
	Vehiculo    *reporteVehiculo `json:"vehiculo"`
}

// Manejador atiende POST /graphql con validación de sesión, rol y profundidad.
type Manejador struct {
	fuente         FuenteDeDatos
	fuentePagos    FuentePagos
	esquema        graphql.Schema
	maxProfundidad int
}

// NuevoManejador construye el esquema GraphQL y configura el límite de profundidad.
func NuevoManejador(fuente FuenteDeDatos) (*Manejador, error) {
	m := &Manejador{
		fuente:         fuente,
		maxProfundidad: MaxProfundidad,
	}
	if fp, ok := fuente.(FuentePagos); ok {
		m.fuentePagos = fp
	}
	esquema, err := construirEsquema(m)
	if err != nil {
		return nil, err
	}
	m.esquema = esquema
	return m, nil
}

// ConPagos conecta una fuente de solicitudes de pago para los reportes por medio de pago.
func (m *Manejador) ConPagos(fp FuentePagos) {
	m.fuentePagos = fp
}

// Rutas monta POST /graphql exigiendo sesión y rol de agente (401 sin token, 403 otro rol).
func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolAgente)).Post("/graphql", m.Atender)
}

// Atender procesa una consulta GraphQL verificando primero el límite de profundidad.
func (m *Manejador) Atender(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Query         string         `json:"query"`
		OperationName string         `json:"operationName"`
		Variables     map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	if pedido.Query == "" {
		respuesta.Error(w, http.StatusBadRequest, "falta el campo query")
		return
	}

	profundidad, err := medirProfundidad(pedido.Query)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{{"message": "consulta GraphQL inválida: " + err.Error()}},
		})
		return
	}
	if profundidad > m.maxProfundidad {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{{
				"message": fmt.Sprintf("la consulta supera la profundidad máxima permitida (%d > %d)", profundidad, m.maxProfundidad),
			}},
		})
		return
	}

	resultado := graphql.Do(graphql.Params{
		Schema:         m.esquema,
		RequestString:  pedido.Query,
		VariableValues: pedido.Variables,
		OperationName:  pedido.OperationName,
		Context:        r.Context(),
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resultado)
}

func construirEsquema(m *Manejador) (graphql.Schema, error) {
	fuente := m.fuente

	tipoEstado := graphql.NewObject(graphql.ObjectConfig{
		Name: "ReporteEstado",
		Fields: graphql.Fields{
			"estado":   &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"cantidad": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"total":    &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
		},
	})

	tipoMedioPago := graphql.NewObject(graphql.ObjectConfig{
		Name: "ReporteMedioPago",
		Fields: graphql.Fields{
			"medio":        &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"cantidad":     &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"aprobados":    &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"porConfirmar": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"vencidos":     &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"anulados":     &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"total":        &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
		},
	})

	var tipoVehiculo *graphql.Object
	var tipoReserva *graphql.Object

	tipoReserva = graphql.NewObject(graphql.ObjectConfig{
		Name: "ReservaResumen",
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return graphql.Fields{
				"id":          &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
				"estado":      &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"fechaInicio": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"fechaFin":    &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"total":       &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
				"medioPago":   &graphql.Field{Type: graphql.String},
				"vehiculo":    &graphql.Field{Type: tipoVehiculo},
			}
		}),
	})

	tipoVehiculo = graphql.NewObject(graphql.ObjectConfig{
		Name: "ReporteVehiculo",
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return graphql.Fields{
				"vehiculoId":       &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
				"marca":            &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"modelo":           &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"tipo":             &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"cantidadReservas": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
				"ingresosTotales":  &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
				"reservas":         &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(tipoReserva)))},
			}
		}),
	})

	query := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"reservasPorEstado": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(tipoEstado))),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					lista, err := fuente.ListarReservas("", 1000, 0)
					if err != nil {
						return nil, err
					}
					mapa := map[string]*reporteEstado{}
					for _, r := range lista {
						item, ok := mapa[r.Estado]
						if !ok {
							item = &reporteEstado{Estado: r.Estado}
							mapa[r.Estado] = item
						}
						item.Cantidad++
						item.Total += r.Total
					}
					salida := make([]reporteEstado, 0, len(mapa))
					for _, v := range mapa {
						salida = append(salida, *v)
					}
					sort.Slice(salida, func(i, j int) bool { return salida[i].Estado < salida[j].Estado })
					return salida, nil
				},
			},
			"pagosPorMedio": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(tipoMedioPago))),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					if m.fuentePagos == nil {
						return []reporteMedioPago{}, nil
					}
					lista, err := m.fuentePagos.ListarSolicitudesPago()
					if err != nil {
						return nil, err
					}
					mapa := map[string]*reporteMedioPago{}
					for _, s := range lista {
						medio := s.Medio
						if medio == "" {
							medio = reservas.MedioTarjeta
						}
						item, ok := mapa[medio]
						if !ok {
							item = &reporteMedioPago{Medio: medio}
							mapa[medio] = item
						}
						item.Cantidad++
						switch s.Estado {
						case reservas.PagoAprobado:
							item.Aprobados++
							if s.MontoCobrado > 0 {
								item.Total += float64(s.MontoCobrado) / 100.0
							} else {
								item.Total += float64(s.Monto) / 100.0
							}
						case reservas.PagoPorConfirmar:
							item.PorConfirmar++
						case reservas.PagoVencido:
							item.Vencidos++
						case reservas.PagoAnulado:
							item.Anulados++
						}
					}
					salida := make([]reporteMedioPago, 0, len(mapa))
					for _, v := range mapa {
						salida = append(salida, *v)
					}
					sort.Slice(salida, func(i, j int) bool { return salida[i].Medio < salida[j].Medio })
					return salida, nil
				},
			},
			"vehiculosMasReservados": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(tipoVehiculo))),
				Args: graphql.FieldConfigArgument{
					"limite": &graphql.ArgumentConfig{Type: graphql.Int},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					listaReservas, err := fuente.ListarReservas("", 1000, 0)
					if err != nil {
						return nil, err
					}
					vehiculos, err := fuente.ListarVehiculos()
					if err != nil {
						return nil, err
					}
					medioPorReserva := map[uint]string{}
					if m.fuentePagos != nil {
						if solicitudes, err := m.fuentePagos.ListarSolicitudesPago(); err == nil {
							for _, s := range solicitudes {
								medio := s.Medio
								if medio == "" {
									medio = reservas.MedioTarjeta
								}
								if s.Estado == reservas.PagoAprobado || medioPorReserva[s.ReservaID] == "" {
									medioPorReserva[s.ReservaID] = medio
								}
							}
						}
					}
					porVehiculo := map[uint]*reporteVehiculo{}
					for _, v := range vehiculos {
						porVehiculo[v.ID] = &reporteVehiculo{
							VehiculoID: int(v.ID),
							Marca:      v.Marca,
							Modelo:     v.Modelo,
							Tipo:       v.Tipo,
							Reservas:   []reservaResumen{},
						}
					}
					for _, r := range listaReservas {
						rv, ok := porVehiculo[r.VehiculoID]
						if !ok {
							rv = &reporteVehiculo{
								VehiculoID: int(r.VehiculoID),
								Marca:      r.Vehiculo.Marca,
								Modelo:     r.Vehiculo.Modelo,
								Tipo:       r.Vehiculo.Tipo,
								Reservas:   []reservaResumen{},
							}
							porVehiculo[r.VehiculoID] = rv
						}
						rv.CantidadReservas++
						rv.IngresosTotales += r.Total
						rv.Reservas = append(rv.Reservas, reservaResumen{
							ID:          int(r.ID),
							Estado:      r.Estado,
							FechaInicio: r.FechaInicio,
							FechaFin:    r.FechaFin,
							Total:       r.Total,
							MedioPago:   medioPorReserva[r.ID],
							Vehiculo:    rv,
						})
					}
					salida := make([]*reporteVehiculo, 0, len(porVehiculo))
					for _, v := range porVehiculo {
						salida = append(salida, v)
					}
					sort.Slice(salida, func(i, j int) bool {
						if salida[i].CantidadReservas != salida[j].CantidadReservas {
							return salida[i].CantidadReservas > salida[j].CantidadReservas
						}
						return salida[i].VehiculoID < salida[j].VehiculoID
					})
					if lim, ok := p.Args["limite"].(int); ok && lim > 0 && lim < len(salida) {
						salida = salida[:lim]
					}
					return salida, nil
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{Query: query})
}

func medirProfundidad(consulta string) (int, error) {
	doc, err := parser.Parse(parser.ParseParams{Source: consulta})
	if err != nil {
		return 0, err
	}
	fragmentos := map[string]*ast.FragmentDefinition{}
	for _, def := range doc.Definitions {
		if frag, ok := def.(*ast.FragmentDefinition); ok && frag.Name != nil {
			fragmentos[frag.Name.Value] = frag
		}
	}
	maxD := 0
	for _, def := range doc.Definitions {
		if op, ok := def.(*ast.OperationDefinition); ok {
			d := profundidadSet(op.SelectionSet, fragmentos, 0, map[string]bool{})
			if d > maxD {
				maxD = d
			}
		}
	}
	return maxD, nil
}

func profundidadSet(set *ast.SelectionSet, frags map[string]*ast.FragmentDefinition, actual int, visitados map[string]bool) int {
	if set == nil {
		return actual
	}
	maxD := actual
	for _, sel := range set.Selections {
		switch s := sel.(type) {
		case *ast.Field:
			d := actual + 1
			if s.SelectionSet != nil {
				d = profundidadSet(s.SelectionSet, frags, actual+1, visitados)
			}
			if d > maxD {
				maxD = d
			}
		case *ast.InlineFragment:
			d := profundidadSet(s.SelectionSet, frags, actual, visitados)
			if d > maxD {
				maxD = d
			}
		case *ast.FragmentSpread:
			if s.Name != nil && !visitados[s.Name.Value] {
				if frag, ok := frags[s.Name.Value]; ok {
					visitados[s.Name.Value] = true
					d := profundidadSet(frag.SelectionSet, frags, actual, visitados)
					delete(visitados, s.Name.Value)
					if d > maxD {
						maxD = d
					}
				}
			}
		}
	}
	return maxD
}
