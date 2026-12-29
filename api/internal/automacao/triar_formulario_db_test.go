package automacao

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/formulario"
)

// De ponta a ponta (spec 055-L1): o envio do formulário cria a tarefa com fonte formulario, o tarefa.criada vira o job
// de disparo e a regra "tarefa criada → triar" preenche responsável, prioridade e prazo; rodar os disparos de novo não
// cria outra execução.
func TestTarefaDoFormularioTriadaPelaRegra(t *testing.T) {
	a := novoMotor(t)
	a.m.acoes = acao.New(a.pool, nil)
	arv := a.novaArvore(t, a.tenantA)
	gestor := a.pessoa(t, a.tenantA)
	regra := a.criar(t, `{"nome":"Triar","gatilho":"tarefa.criada","condicoes":[],"acoes":[{"tipo":"triar",
		"candidatos":["`+gestor.UsuarioID.String()+`"],"criterio":"menos_carga","prioridade":"alta","prazoDiasUteis":2}]}`)
	f, err := formulario.CriarFormulario(t.Context(), a.pool, gestor, arv.lista, formulario.EntradaFormulario{Nome: new("Contato"),
		Perguntas: &[]formulario.PerguntaFormulario{{ID: "nome", Tipo: "texto_curto", Titulo: "Nome", Obrigatoria: true, Destino: "nome"}}},
		pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	if err := id.Scan(f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := formulario.PublicarFormulario(t.Context(), a.pool, gestor, id); err != nil {
		t.Fatal(err)
	}
	k, err := formulario.NovaChaveIP("segredo-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	envio := formulario.EnvioFormulario{Respostas: []formulario.RespostaEnviada{{PerguntaID: "nome", Valor: json.RawMessage(`"Maria"`)}}}
	if _, err := formulario.EnviarFormulario(t.Context(), a.pool, formulario.PortasFormulario{Chave: k}, f.Token,
		formulario.EnvioPublico{Envio: envio, IP: "203.0.113.7"}); err != nil {
		t.Fatal(err)
	}
	feitos := map[int64]bool{}
	if n := a.rodarDisparos(t, feitos); n != 1 {
		t.Fatalf("disparos = %d, quero o do envio", n)
	}
	execs := a.execucoes(t, regra)
	if len(execs) != 1 {
		t.Fatalf("execuções = %d", len(execs))
	}
	if got := a.campo(t, "SELECT fonte FROM execucoes_automacao WHERE id = $1", execs[0]); got != "formulario" {
		t.Errorf("fonte = %s, quero formulario", got)
	}
	if _, err := a.m.executar(t.Context(), a.tenantA, execs[0], a.meioDia); err != nil {
		t.Fatal(err)
	}
	var resp pgtype.UUID
	var prio string
	var prazo pgtype.Timestamptz
	err = a.pool.QueryRow(t.Context(), `SELECT responsavel_id, prioridade, prazo FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`,
		a.tenantA).Scan(&resp, &prio, &prazo)
	if err != nil {
		t.Fatal(err)
	}
	if want := tarefa.PrazoEmDiasUteis(time.Now().In(tarefa.FusoSP), 2); resp != gestor.UsuarioID || prio != "alta" || !prazo.Time.Equal(want) {
		t.Fatalf("triagem = %v %s %v, quero a pessoa, alta e %v", resp, prio, prazo.Time, want)
	}
	clear(feitos)
	if a.rodarDisparos(t, feitos); len(a.execucoes(t, regra)) != 1 {
		t.Errorf("rodar os disparos de novo criou outra execução")
	}
}
