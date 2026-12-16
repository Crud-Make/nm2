package acervo

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

type leitorFalso struct{ pasta, cursor string }

func (l *leitorFalso) ListarPasta(_ context.Context, _ pgtype.UUID, id, cursor string) (drive.Listagem, error) {
	l.pasta, l.cursor = id, cursor
	return drive.Listagem{Pasta: "Clientes", Cursor: "c2"}, nil
}

func (*leitorFalso) LerDocumento(context.Context, pgtype.UUID, string, int) (drive.Documento, error) {
	return drive.Documento{Nome: "a.pdf", Parte: 1, Partes: 2, Texto: "senha: abc123"}, nil
}

func TestLeituraDoDrive(t *testing.T) {
	l := &leitorFalso{}
	a := New(nil, nil).ComLeitura(l)
	r, ok := a.chamarLeitura(context.Background(), ia.Chamada{Nome: ListarPastaDrive.Nome,
		Entrada: []byte(`{"pasta":"https://drive.google.com/drive/folders/1AbCdEfGhIjK","cursor":"c1"}`)}, equipe.Pedido{})
	if !ok || l.pasta != "1AbCdEfGhIjK" || l.cursor != "c1" || !strings.Contains(r.Conteudo, `"cursor":"c2"`) {
		t.Fatalf("listar: %v %+v %q", ok, l, r.Conteudo)
	}
	r, ok = a.chamarLeitura(context.Background(), ia.Chamada{Nome: LerDocumento.Nome, Entrada: []byte(`{"documento":"a.pdf"}`)}, equipe.Pedido{})
	if !ok || strings.Contains(r.Conteudo, "abc123") || !strings.Contains(r.Conteudo, `"partes":2`) {
		t.Fatalf("ler: %v %q", ok, r.Conteudo)
	}
}
