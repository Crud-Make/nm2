package iateste

import (
	"context"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

func TestFalso_SegueORoteiro(t *testing.T) {
	f := Novo(Chamadas(ia.Chamada{ID: "1", Nome: "passar"}), Falha(ia.ErrIndisponivel), Texto("pronto"))
	p := ia.Pedido{Modelo: ia.ModeloRapido}
	r, err := f.Conversar(context.Background(), p)
	if err != nil || len(r.Chamadas) != 1 || r.Uso.Modelo != ia.ModeloRapido {
		t.Fatalf("1ª = %+v, %v", r, err)
	}
	if _, err := f.Conversar(context.Background(), p); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("2ª erro = %v, quero ErrIndisponivel", err)
	}
	if r, _ := f.Conversar(context.Background(), p); r.Texto != "pronto" {
		t.Fatalf("3ª texto = %q", r.Texto)
	}
	if _, err := f.Conversar(context.Background(), p); !errors.Is(err, ErrRoteiroAcabou) {
		t.Fatalf("4ª erro = %v, quero ErrRoteiroAcabou", err)
	}
	if len(f.Pedidos()) != 4 {
		t.Errorf("pedidos = %d, quero 4", len(f.Pedidos()))
	}
}
