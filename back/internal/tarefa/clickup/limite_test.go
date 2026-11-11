package clickup_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup/clickupteste"
)

func TestEsperaQuandoSobramPoucos(t *testing.T) {
	srv := clickupteste.Novo(t)
	r := novoRelogio()
	reset := r.agora.Add(40 * time.Second)
	srv.Restantes(5, reset)
	c := srv.Cliente(clickupteste.Token, clickup.ComRelogio(r.Agora, r.Dormir))
	if _, err := c.Workspaces(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(r.esperas) != 0 {
		t.Fatalf("esperou antes do primeiro pedido: %v", r.esperas)
	}
	srv.Restantes(50, reset)
	if _, err := c.Workspaces(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(r.esperas) != 1 || r.esperas[0] != 40*time.Second {
		t.Fatalf("esperas = %v, quero [40s]", r.esperas)
	}
}

func TestNaoEsperaComFolga(t *testing.T) {
	srv := clickupteste.Novo(t)
	r := novoRelogio()
	srv.Restantes(6, r.agora.Add(time.Minute))
	c := srv.Cliente(clickupteste.Token, clickup.ComRelogio(r.Agora, r.Dormir))
	for range 3 {
		if _, err := c.Workspaces(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.esperas) != 0 {
		t.Fatalf("esperas = %v", r.esperas)
	}
}

func TestTetoDe90PorMinuto(t *testing.T) {
	srv := clickupteste.Novo(t)
	r := novoRelogio()
	c := srv.Cliente(clickupteste.Token, clickup.ComRelogio(r.Agora, r.Dormir))
	for range clickup.TetoPorMinuto + 1 {
		if _, err := c.Tags(t.Context(), clickupteste.EspacoID); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.esperas) != 1 || r.esperas[0] != time.Minute {
		t.Fatalf("esperas = %v, quero [1m] no 91º pedido", r.esperas)
	}
	if srv.Pedidos() != clickup.TetoPorMinuto+1 {
		t.Fatalf("pedidos = %d", srv.Pedidos())
	}
}

func TestLimite429NaoEsperaSozinho(t *testing.T) {
	srv := clickupteste.Novo(t)
	r := novoRelogio()
	srv.Limitar(r.agora.Add(30 * time.Second))
	c := srv.Cliente(clickupteste.Token, clickup.ComRelogio(r.Agora, r.Dormir))
	_, err := c.Workspaces(t.Context())
	var limite *clickup.ErrLimite
	if !errors.As(err, &limite) || len(r.esperas) != 0 {
		t.Fatalf("erro = %v, esperas = %v", err, r.esperas)
	}
}
