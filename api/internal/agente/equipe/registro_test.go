package equipe

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

type itemComFonte struct{ f string }

func (i itemComFonte) NomeDaFonte() string { return i.f }

// leituraDeUm é a ferramenta que leu um cliente só, com o nome dele no resultado.
type leituraDeUm struct{ Nome, id string }

func (l leituraDeUm) AlvoDaConsulta() (tipo, id string) { return "cliente", l.id }

// Spec 116, item 13: o registro diz de quem foi a consulta só pelo ID; a que não é de um só fica sem alvo.
func TestRegistro_DizDeQuemFoiSoPeloID(t *testing.T) {
	var regs []Registro
	ctx := ComRegistro(t.Context(), func(_ context.Context, r Registro) { regs = append(regs, r) })
	DevolverConteudo(ctx, "ver", pgtype.UUID{}, "teste", leituraDeUm{"Fulana Fictícia", "id-1"}, nil, "")
	Devolver(ctx, "ver", pgtype.UUID{}, leituraDeUm{Nome: "Fulana Fictícia"}, nil, "")
	Devolver(ctx, "ver", pgtype.UUID{}, leituraDeUm{"Fulana Fictícia", "id-1"}, errors.New("x"), "frase")
	for i, quer := range []string{`{"alvo":{"tipo":"cliente","id":"id-1"}}`, "", ""} {
		if veio := string(regs[i].Parametros); veio != quer {
			t.Errorf("registro %d: parâmetros = %q, quer %q", i, veio, quer)
		}
	}
}

func TestRegistroDasFerramentas(t *testing.T) {
	var regs []Registro
	ctx := ComRegistro(context.Background(), func(_ context.Context, r Registro) { regs = append(regs, r) })
	Devolver(ctx, "lista", pgtype.UUID{}, []itemComFonte{{"a"}, {"b"}, {"a"}}, nil, "")
	Devolver(ctx, "um", pgtype.UUID{}, struct{}{}, nil, "")
	Devolver(ctx, "falha", pgtype.UUID{}, nil, errors.New("x"), "frase")
	Recusar(ctx, Desconhecida, pgtype.UUID{}, "frase")
	quer := []Registro{
		{Ferramenta: "lista", Resultado: ResultadoOk, Itens: 3, Fontes: []string{"a", "b"}},
		{Ferramenta: "um", Resultado: ResultadoOk, Itens: 1},
		{Ferramenta: "falha", Resultado: ResultadoErro},
		{Ferramenta: Desconhecida, Resultado: ResultadoRecusada},
	}
	if len(regs) != len(quer) {
		t.Fatalf("registros=%+v", regs)
	}
	for i, q := range quer {
		r := regs[i]
		if r.Ferramenta != q.Ferramenta || r.Resultado != q.Resultado || r.Itens != q.Itens || len(r.Fontes) != len(q.Fontes) {
			t.Errorf("registro %d = %+v, quer %+v", i, r, q)
		}
	}
	Devolver(context.Background(), "sem registro", pgtype.UUID{}, 1, nil, "") // sem ComRegistro só loga
}
