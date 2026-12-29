package orquestrador

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 111 da pergunta ao aceite: a distribuição só grava pelo cartão, o segundo cartão da resposta não nasce, o aceite
// diz a linha que mudou e o repetido não troca de novo.
func TestInterno_DistribuicaoDaPerguntaAoAceite(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	if _, err := a.pool.Exec(t.Context(), `UPDATE usuarios SET nome = 'Caio' WHERE id = $1`, e.outro); err != nil {
		t.Fatal(err)
	}
	var fica, muda pgtype.UUID
	nova := `INSERT INTO tarefas (tenant_id, descricao, origem, motivo) VALUES ($1, $2, 'pessoa', 'x') RETURNING id`
	a.scan(t, nova, &fica, e.tenant, "Pedir extrato")
	a.scan(t, nova, &muda, e.tenant, "Ligar para o banco")
	propor := func(id string, tarefas ...pgtype.UUID) ia.Chamada {
		b, _ := json.Marshal(map[string]any{"pessoas": []any{map[string]any{"responsavel": "Caio", "tarefas": tarefas}}})
		return ia.Chamada{ID: id, Nome: "propor_distribuicao", Entrada: b}
	}
	u := usuario.New(a.pool)
	a.n.agentes.Tarefas = tarefas.NovaConversa(a.pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil,
		iateste.Novo(iateste.Chamadas(propor("c1", fica, muda), propor("c2", fica)), iateste.Texto("Deixei no cartão.")))
	a.perguntar(t, e)
	id := a.propostaDaConversa(t, e)
	p, err := a.cartoes().VerProposta(t.Context(), quem(e.tenant, e.usuario), id)
	if err != nil || p.Tipo != tarefas.AcaoDistribuir || !strings.Contains(p.Resumo, "Para Caio (tem 0 abertas, recebe 2)") {
		t.Fatalf("cartão = %+v, %v", p, err)
	}
	comDono := `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND responsavel_id IS NOT NULL`
	if n := a.contar(t, comDono, e.tenant); n != 0 {
		t.Fatalf("%d tarefa(s) trocada(s) antes do aceite", n)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE tarefas SET prazo = now() WHERE id = $1`, muda); err != nil {
		t.Fatal(err)
	}
	codigo, corpo := a.aceitarPorHTTP(t, e, id.String())
	if codigo != http.StatusOK || !strings.Contains(corpo, "Distribuí 1 de 2") || !strings.Contains(corpo, "Ligar para o banco: o prazo mudou") {
		t.Fatalf("aceite = %d %s", codigo, corpo)
	}
	a.aceitarPorHTTP(t, e, id.String())
	if n := a.contar(t, `SELECT count(*) FROM caco_acoes WHERE tenant_id = $1`, e.tenant); n != 1 || a.contar(t, comDono, e.tenant) != 1 {
		t.Errorf("registros depois de dois aceites = %d, quer 1", n)
	}
}

// Nenhuma linha aplicada: o cartão diz por quê (422) e segue aberto.
func TestInterno_AcaoNaoFeitaDizOMotivo(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	ex.erroExec = &equipe.NaoFeita{Motivo: "Não troquei nenhuma tarefa."}
	codigo, corpo := a.aceitarPorHTTP(t, e, id.String())
	if codigo != http.StatusUnprocessableEntity || !strings.Contains(corpo, "Não troquei nenhuma tarefa.") || a.status(t, e, id) != internaAberta {
		t.Errorf("aceite = %d %s, proposta %q", codigo, corpo, a.status(t, e, id))
	}
}
