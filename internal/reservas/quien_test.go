package reservas

import (
	"errors"
	"testing"
)

func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "pendiente", CreadoPor: "ana"},
		2: {ID: 2, Estado: "pendiente", CreadoPor: "eva"},
	}}
	srv := NuevoServicio(repo)

	listaEva, err := srv.ListarPara(Quien{Nombre: "eva"}, "", 20, 0)
	if err != nil || len(listaEva) != 1 || listaEva[0].ID != 2 {
		t.Fatalf("eva debía ver solo su reserva, vio %+v (err=%v)", listaEva, err)
	}
	if _, err := srv.VerPara(Quien{Nombre: "eva"}, 1); !errors.Is(err, ErrNoEsSuya) {
		t.Fatalf("eva no debía ver la reserva de ana, err=%v", err)
	}
	listaLuis, err := srv.ListarPara(Quien{Nombre: "luis", Administra: true}, "", 20, 0)
	if err != nil || len(listaLuis) != 2 {
		t.Fatalf("luis debía ver todas las reservas, vio %d", len(listaLuis))
	}
}

func TestSoloQuienAdministraCambiaElEstadoYClienteCancelaLaSuya(t *testing.T) {
	repo := &repoFalso{reservas: map[uint]Reserva{
		1: {ID: 1, Estado: "pendiente", CreadoPor: "ana"},
	}}
	avisos := &avisadorFalso{}
	srv := NuevoServicio(repo)
	srv.AvisarCon(avisos)

	// Ana no puede confirmar
	if _, err := srv.CambiarEstadoPor(Quien{Nombre: "ana"}, 1, "confirmada"); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("ana no debía cambiar estado, err=%v", err)
	}
	// Ana sí puede cancelar su propia reserva y avisa al negocio (agente)
	res, err := srv.CancelarPor(Quien{Nombre: "ana"}, 1)
	if err != nil || res.Estado != "cancelada" {
		t.Fatalf("ana debía poder cancelar su reserva: %+v, err=%v", res, err)
	}
	if len(avisos.alNegocio) != 1 || avisos.alNegocio[0].Estado != "cancelada" {
		t.Fatalf("el negocio debía recibir aviso WebSocket de cancelación, recibió %+v", avisos.alNegocio)
	}
}
