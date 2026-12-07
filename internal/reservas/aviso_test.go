package reservas

import (
	"errors"
	"testing"
)

type repoFalso struct {
	reservas       map[uint]Reserva
	errorAlGuardar error
}

func (r *repoFalso) ClienteExiste(uint) (bool, error)                       { return true, nil }
func (r *repoFalso) VehiculoExiste(uint) (bool, error)                      { return true, nil }
func (r *repoFalso) CrearReserva(*Reserva) error                            { return nil }
func (r *repoFalso) ListarReservas(string, int, int) ([]Reserva, error) {
	salida := make([]Reserva, 0, len(r.reservas))
	for _, res := range r.reservas {
		salida = append(salida, res)
	}
	return salida, nil
}
func (r *repoFalso) ListarReservasDe(creadoPor, estado string, _, _ int) ([]Reserva, error) {
	var salida []Reserva
	for _, res := range r.reservas {
		if res.CreadoPor == creadoPor && (estado == "" || res.Estado == estado) {
			salida = append(salida, res)
		}
	}
	return salida, nil
}
func (r *repoFalso) BorrarReserva(uint) (bool, error)                       { return false, nil }
func (r *repoFalso) ListarVehiculos() ([]Vehiculo, error)                   { return nil, nil }
func (r *repoFalso) ListarSucursales() ([]Sucursal, error)                  { return nil, nil }
func (r *repoFalso) ListarClientes() ([]Cliente, error)                     { return nil, nil }
func (r *repoFalso) ListarUsuarios() ([]Usuario, error)                     { return nil, nil }
func (r *repoFalso) ListarPagos() ([]Pago, error)                           { return nil, nil }

func (r *repoFalso) BuscarReserva(id uint) (Reserva, error) {
	res, ok := r.reservas[id]
	if !ok {
		return Reserva{}, ErrNoEncontrado
	}
	return res, nil
}

func (r *repoFalso) GuardarReserva(res *Reserva) error {
	if r.errorAlGuardar != nil {
		return r.errorAlGuardar
	}
	r.reservas[res.ID] = *res
	return nil
}

type envio struct {
	quien string
	aviso Aviso
}

type avisadorFalso struct {
	enviados  []envio
	alNegocio []Aviso
}

func (a *avisadorFalso) Enviar(quien string, av Aviso) {
	a.enviados = append(a.enviados, envio{quien: quien, aviso: av})
}

func (a *avisadorFalso) AvisarAlNegocio(av Aviso) {
	a.alNegocio = append(a.alNegocio, av)
}

func TestCambiarEstadoAvisaALaDuena(t *testing.T) {
	repo := &repoFalso{
		reservas: map[uint]Reserva{
			1: {ID: 1, ClienteID: 1, VehiculoID: 1, Estado: "pendiente", CreadoPor: "ana"},
		},
	}
	avisador := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisador)

	res, err := servicio.CambiarEstado(1, "confirmada")
	if err != nil {
		t.Fatalf("no se esperaba error y llegó: %v", err)
	}
	if res.Estado != "confirmada" {
		t.Fatalf("se esperaba estado confirmada y quedó %q", res.Estado)
	}
	if len(avisador.enviados) != 1 {
		t.Fatalf("se esperaba 1 aviso y se enviaron %d", len(avisador.enviados))
	}
	got := avisador.enviados[0]
	if got.quien != "ana" {
		t.Fatalf("se esperaba avisar a ana y se avisó a %q", got.quien)
	}
	if got.aviso.Tipo != "estado_cambiado" || got.aviso.ID != 1 || got.aviso.Estado != "confirmada" {
		t.Fatalf("aviso inesperado: %+v", got.aviso)
	}
}

func TestTransicionProhibidaNoAvisa(t *testing.T) {
	repo := &repoFalso{
		reservas: map[uint]Reserva{
			1: {ID: 1, ClienteID: 1, VehiculoID: 1, Estado: "pendiente", CreadoPor: "ana"},
		},
	}
	avisador := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisador)

	_, err := servicio.CambiarEstado(1, "finalizada")
	if !errors.Is(err, ErrTransicion) {
		t.Fatalf("se esperaba ErrTransicion y llegó: %v", err)
	}
	if len(avisador.enviados) != 0 {
		t.Fatalf("no debía avisar en transición prohibida, pero envió %d avisos", len(avisador.enviados))
	}
}

func TestErrorAlGuardarNoAvisa(t *testing.T) {
	repo := &repoFalso{
		reservas: map[uint]Reserva{
			1: {ID: 1, ClienteID: 1, VehiculoID: 1, Estado: "pendiente", CreadoPor: "ana"},
		},
		errorAlGuardar: errors.New("fallo de escritura"),
	}
	avisador := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisador)

	_, err := servicio.CambiarEstado(1, "confirmada")
	if err == nil {
		t.Fatal("se esperaba error al guardar")
	}
	if len(avisador.enviados) != 0 {
		t.Fatalf("no debía avisar si falló GuardarReserva, pero envió %d avisos", len(avisador.enviados))
	}
}
