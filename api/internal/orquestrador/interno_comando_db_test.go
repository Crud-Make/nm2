package orquestrador

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 063, item 3, contra o Postgres: "confirma" e "cancela" valem como o botão do cartão aberto.

// falar grava a fala seguinte da pessoa e roda o assinante sobre ela, como a pergunta em texto.
func (a ambienteInterno) falar(t *testing.T, e *equipeInterna, texto string) {
	t.Helper()
	a.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto) VALUES ($1, $2, $3, $4) RETURNING id`,
		&e.mensagem, e.tenant, e.conversa, e.usuario, texto)
	a.perguntar(t, *e)
}

func (a ambienteInterno) status(t *testing.T, e equipeInterna, id pgtype.UUID) string {
	t.Helper()
	var s string
	a.scan(t, `SELECT status FROM propostas_agente_interno WHERE tenant_id = $1 AND id = $2`, &s, e.tenant, id)
	return s
}

func TestInterno_ConfirmaPelaFala(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	a.falar(t, &e, "Confirma!")
	if got := a.respostas(t, e); got[len(got)-1] != textoFaltaDado || a.status(t, e, id) != internaAberta {
		t.Fatalf("confirma sem responsável = %q, %s", got, a.status(t, e, id))
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE propostas_agente_interno SET rascunho = rascunho || jsonb_build_object('responsavelId', $3::text)
		WHERE tenant_id = $1 AND id = $2`, e.tenant, id, e.outro.String()); err != nil {
		t.Fatal(err)
	}
	a.falar(t, &e, "confirmo.")
	if got := a.respostas(t, e); got[len(got)-1] != textoConfirmou || a.status(t, e, id) != internaAceita {
		t.Fatalf("confirmo = %q, %s", got, a.status(t, e, id))
	}
	if n := a.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, e.tenant); n != 1 || len(a.modelo.Pedidos()) != 1 {
		t.Fatalf("tarefas = %d, chamadas ao modelo = %d (só a da proposta)", n, len(a.modelo.Pedidos()))
	}
}

func TestInterno_CancelaPelaFala(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	a.falar(t, &e, "  Cancelar ")
	if got := a.respostas(t, e); got[len(got)-1] != textoCancelou || a.status(t, e, id) != internaRecusada {
		t.Fatalf("cancelar = %q, %s", got, a.status(t, e, id))
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'agente_interno.proposta_rejeitada.v1'`, e.tenant); n != 1 {
		t.Fatalf("eventos rejeitada = %d", n)
	}
}

// Outra frase com cartão aberto, ou "confirma" sem cartão, é pergunta normal: vai ao classificador e o cartão segue aberto.
func TestInterno_FalaQueNaoEComando(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9), classificou("nenhum", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	a.falar(t, &e, "confirma a tarefa amanhã")
	if got := a.respostas(t, e); got[len(got)-1] != textoForaDoEscopo || a.status(t, e, id) != internaAberta {
		t.Fatalf("frase = %q, %s", got, a.status(t, e, id))
	}
	b := novoInterno(t, classificou("nenhum", 0.9))
	eb := b.equipe(t)
	b.falar(t, &eb, "confirma")
	if got := b.respostas(t, eb); !slices.Equal(got, []string{textoForaDoEscopo}) || len(b.modelo.Pedidos()) != 2 { // classificador + chat livre (064)
		t.Fatalf("sem cartão = %q", got)
	}
}

// A pergunta em voz carrega a entrada até o evento de medição.
func TestInterno_EntradaNoEvento(t *testing.T) {
	a := novoInterno(t, classificou("nenhum", 0.9))
	e := a.equipe(t)
	var id pgtype.UUID
	a.scan(t, `SELECT uuidv7()`, &id)
	r := recebidoDe(e, id)
	r.Dados["entrada"] = "voz"
	if err := a.n.Responder(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	var entrada string
	a.scan(t, `SELECT dados->>'entrada' FROM eventos WHERE tenant_id = $1 AND nome = 'agente_interno.pergunta.v1'`, &entrada, e.tenant)
	if entrada != "voz" {
		t.Fatalf("entrada = %q", entrada)
	}
}
