package eventos

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Cenários 1, 2 e 11: evento e job nascem juntos; repetido não grava nem enfileira de novo.
func TestPublicarRepetidoNaoDuplica(t *testing.T) {
	a := novoAmbiente(t)
	e := Evento{Nome: "teste_repetido.publicado.v1", Chave: "k1", Dados: Dados{"conversaId": id(t, a.pool), "canal": "whatsapp"}}
	for range 2 {
		if err := a.publicar(t.Context(), t, a.tenantA, e); err != nil {
			t.Fatal(err)
		}
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, a.tenantA, e.Nome); n != 1 {
		t.Fatalf("eventos = %d; quero 1", n)
	}
	n := a.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'eventos.distribuir' AND args->>'tenantId' = $1`, a.tenantA.String())
	if n != 1 {
		t.Fatalf("jobs de distribuição = %d; quero 1", n)
	}
}

// Cenário 1: rollback de quem publicou leva o evento e o job junto.
func TestPublicarSomeNoRollback(t *testing.T) {
	a := novoAmbiente(t)
	falha := errors.New("caso de uso falhou")
	err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error {
		if err := Publicar(t.Context(), tx, a.tenantA, Evento{Nome: "teste_rollback.publicado.v1", Chave: "k"}); err != nil {
			return err
		}
		return falha
	})
	if !errors.Is(err, falha) {
		t.Fatal(err)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1`, a.tenantA); n != 0 {
		t.Fatalf("eventos = %d depois do rollback", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM river_job WHERE args->>'tenantId' = $1`, a.tenantA.String()); n != 0 {
		t.Fatalf("jobs = %d depois do rollback", n)
	}
}

// Cenário 12: nome fora do padrão ou dado que não é id nem enum é erro, e nada é gravado.
func TestPublicarRecusaEventoInvalido(t *testing.T) {
	a := novoAmbiente(t)
	casos := map[string]Evento{
		"nome sem versão":  {Nome: "teste.publicado", Chave: "k"},
		"nome maiúsculo":   {Nome: "Teste.publicado.v1", Chave: "k"},
		"sem chave":        {Nome: "teste.publicado.v1"},
		"nome de pessoa":   {Nome: "teste.publicado.v1", Chave: "k", Dados: Dados{"nome": "Maria"}},
		"id que não é id":  {Nome: "teste.publicado.v1", Chave: "k", Dados: Dados{"contatoId": "11987654321"}},
		"enum com texto":   {Nome: "teste.publicado.v1", Chave: "k", Dados: Dados{"canal": "oi, tudo bem?"}},
		"telefone em tipo": {Nome: "teste.publicado.v1", Chave: "k", Dados: Dados{"tipo": "11987654321"}},
	}
	for nome, e := range casos {
		if err := a.publicar(t.Context(), t, a.tenantA, e); !errors.Is(err, ErrEventoInvalido) {
			t.Errorf("%s: err = %v; quero ErrEventoInvalido", nome, err)
		}
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1`, a.tenantA); n != 0 {
		t.Fatalf("gravou %d eventos inválidos", n)
	}
}

// Cenário 5: o assinante na transação recebe o Extra, que não é gravado; erro dele volta atrás.
func TestAssinanteNaTransacaoRecebeExtraSemGravar(t *testing.T) {
	a := novoAmbiente(t)
	nome := Declarar("teste_natx.publicado.v1")
	var recebido Recebido
	AssinarNaTransacao(nome, "espiao", func(_ context.Context, _ pgx.Tx, r Recebido) error {
		recebido = r
		return nil
	})
	e := Evento{Nome: nome, Chave: "k", Dados: Dados{"canal": "instagram"}, Extra: map[string]any{"nome": "Maria Sigilo"}}
	if err := a.publicar(t.Context(), t, a.tenantA, e); err != nil {
		t.Fatal(err)
	}
	if recebido.Extra == nil || recebido.TenantID != a.tenantA || !recebido.ID.Valid {
		t.Fatalf("assinante recebeu %+v", recebido)
	}
	var linha string
	if err := a.pool.QueryRow(t.Context(), `SELECT row_to_json(e)::text FROM eventos e WHERE tenant_id = $1`, a.tenantA).Scan(&linha); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(linha, "Maria") {
		t.Fatalf("Extra gravado: %s", linha)
	}
}
