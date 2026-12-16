package email

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
)

type caixaFalsa struct{ consulta string }

func (c *caixaFalsa) Buscar(_ context.Context, q string, _ int) ([]gmail.Resumo, error) {
	c.consulta = q
	return []gmail.Resumo{{ID: "1", Assunto: "Intimação"}}, nil
}

func (c *caixaFalsa) Mensagem(context.Context, string) (microsoft.Email, error) {
	return microsoft.Email{Texto: strings.Repeat("a", maxTexto+10)}, nil
}

func TestSemGmail(t *testing.T) {
	a := New(func(context.Context, pgtype.UUID) (Caixa, error) { return nil, ErrDesconectado }, nil)
	r, err := a.ResponderEquipe(context.Background(), equipe.Pedido{})
	if err != nil || r.Texto != SemGmail {
		t.Fatalf("got %q, %v", r.Texto, err)
	}
}

func TestFerramentas(t *testing.T) {
	cx := &caixaFalsa{}
	r := chamar(context.Background(), cx, pgtype.UUID{}, ia.Chamada{Nome: ListarEmails.Nome, Entrada: []byte(`{"consulta":"is:unread"}`)})
	if r.Erro || cx.consulta != "is:unread" || !strings.Contains(r.Conteudo, "Intimação") {
		t.Fatalf("listar: %+v", r)
	}
	r = chamar(context.Background(), cx, pgtype.UUID{}, ia.Chamada{Nome: LerEmail.Nome, Entrada: []byte(`{"id":"1"}`)})
	if r.Erro || !strings.Contains(r.Conteudo, "[texto cortado]") {
		t.Fatalf("ler: %.100s", r.Conteudo)
	}
}
