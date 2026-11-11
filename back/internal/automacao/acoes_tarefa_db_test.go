package automacao

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// statusDoEspaco cria os status do espaço na ordem dada: nome e grupo.
func (a *motor) statusDoEspaco(t *testing.T, tenant, espaco pgtype.UUID, pares ...string) []pgtype.UUID {
	t.Helper()
	var ids []pgtype.UUID
	for i := 0; i+1 < len(pares); i += 2 {
		var id pgtype.UUID
		err := a.pool.QueryRow(t.Context(), `INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, tenant, espaco, pares[i], pares[i+1], i).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

func (a *motor) pessoa(t *testing.T, tenant pgtype.UUID) sessao.Identidade {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7() || '@teste.br', 'Ana', 'admin', 'x') RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return sessao.Identidade{TenantID: tenant, UsuarioID: id, Papel: sessao.Admin}
}

// rodarDisparos roda, como o worker, cada job automacao.disparar do tenant ainda não rodado; devolve quantos rodou.
func (a *motor) rodarDisparos(t *testing.T, feitos map[int64]bool) int {
	t.Helper()
	rows, _ := a.pool.Query(t.Context(), `SELECT id, args FROM river_job WHERE kind = 'automacao.disparar'
		AND args->>'tenantId' = $1 ORDER BY id`, a.tenantA.String())
	type job struct {
		ID   int64
		Args []byte
	}
	jobs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[job])
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, j := range jobs {
		var args gatilho.DispararArgs
		if feitos[j.ID] {
			continue
		}
		if err := json.Unmarshal(j.Args, &args); err != nil {
			t.Fatal(err)
		}
		if err := a.m.disparar(t.Context(), args); err != nil {
			t.Fatal(err)
		}
		feitos[j.ID], n = true, n+1
	}
	return n
}

// De ponta a ponta: a pessoa muda o status, o evento vira o job de disparo, a execução muda o status pela regra com
// fonte automacao, e o status_mudou que a ação publica não vira outro disparo ("status mudou → mudar status" sem laço).
func TestAcaoDeTarefaDePontaAPontaSemLaco(t *testing.T) {
	a := novoMotor(t)
	a.m.acoes = acao.New(a.pool, nil)
	arv := a.novaArvore(t, a.tenantA)
	st := a.statusDoEspaco(t, a.tenantA, arv.espaco, "Aberto", "nao_iniciado", "Fazendo", "ativo", "Feito", "fechado")
	id := a.novaTarefa(t, a.tenantA, arv.lista, pgtype.UUID{}, "Contestação", "media")
	regra := a.criar(t, `{"nome":"Fecha","gatilho":"tarefa.status_mudou","condicoes":[],
		"acoes":[{"tipo":"mudar_status","statusId":"`+st[2].String()+`"}]}`)
	if _, err := tarefa.MudarLugar(t.Context(), a.pool, a.pessoa(t, a.tenantA), id, st[1], pgtype.UUID{}); err != nil {
		t.Fatal(err)
	}
	feitos := map[int64]bool{}
	if n := a.rodarDisparos(t, feitos); n != 1 {
		t.Fatalf("disparos = %d, quero o da pessoa", n)
	}
	execs := a.execucoes(t, regra)
	if len(execs) != 1 {
		t.Fatalf("execuções = %d", len(execs))
	}
	if _, err := a.m.executar(t.Context(), a.tenantA, execs[0], a.meioDia); err != nil {
		t.Fatal(err)
	}
	if got := a.campo(t, "SELECT resultado FROM execucoes_automacao WHERE id = $1", execs[0]); got != "sucesso" {
		t.Errorf("execução = %s", got)
	}
	if got := a.campo(t, "SELECT status_id::text FROM tarefas WHERE id = $1", id); got != st[2].String() {
		t.Errorf("status = %s, quero Feito", got)
	}
	fontes := a.campo(t, `SELECT string_agg(fonte, ',' ORDER BY em, id) FROM tarefas_historico WHERE tarefa_id = $1 AND campo = 'statusId'`, id)
	eventos := a.campo(t, `SELECT string_agg(dados->>'fonte', ',' ORDER BY criado_em, id) FROM eventos
		WHERE nome = 'tarefa.status_mudou.v1' AND dados->>'tarefaId' = $1::text`, id)
	if fontes != "pessoa,automacao" || eventos != "pessoa,automacao" {
		t.Errorf("histórico = %s, eventos = %s", fontes, eventos)
	}
	if n := a.rodarDisparos(t, feitos); n != 0 || len(a.execucoes(t, regra)) != 1 {
		t.Errorf("o evento da ação disparou de novo: disparos = %d", n)
	}
}

// Ao salvar, o id de outro escritório é 422 com o campo, e ação de tarefa em regra de conversa é recusada.
func TestRegraComAcaoDeTarefaValidaAoSalvar(t *testing.T) {
	a := novoMotor(t)
	a.m.acoes = acao.New(a.pool, nil)
	arvB := a.novaArvore(t, a.tenantB)
	doB := a.statusDoEspaco(t, a.tenantB, arvB.espaco, "Aberto", "nao_iniciado")[0]
	corpo := `{"nome":"x","gatilho":"tarefa.criada","condicoes":[],"acoes":[{"tipo":"mudar_status","statusId":"` + doB.String() + `"}]}`
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", corpo)
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "statusId") {
		t.Errorf("status do B = %d %s", resp.Code, resp.Body)
	}
	conversa := `{"nome":"x","gatilho":"mensagem.recebida","condicoes":[],"acoes":[{"tipo":"comentar","texto":"oi"}]}`
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", conversa); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("comentar em conversa = %d %s", resp.Code, resp.Body)
	}
	deTarefa := `{"nome":"x","gatilho":"tarefa.criada","condicoes":[],"acoes":[{"tipo":"comentar","texto":"oi"}]}`
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", deTarefa); resp.Code != http.StatusCreated {
		t.Errorf("comentar em tarefa = %d %s", resp.Code, resp.Body)
	}
}
