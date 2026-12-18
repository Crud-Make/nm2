package equipe

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

type itemComFonte struct{ f string }

func (i itemComFonte) NomeDaFonte() string { return i.f }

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
