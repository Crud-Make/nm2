package acao

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// mesa é o ClickNM de um escritório: um espaço com a lista da tarefa e os status dele (aberto, fazendo, feito), outro
// espaço com uma lista e um status próprios, uma tag em cada espaço e duas pessoas ativas mais uma que saiu.
type mesa struct {
	ambiente
	lista, outraLista, aberto, fazendo, feito, statusDeFora, pronto pgtype.UUID
	tag, tagDeFora, ana, bia, saiu, tarefa                          pgtype.UUID
}

func novaMesa(t *testing.T) mesa {
	t.Helper()
	m := mesa{ambiente: novoAmbiente(t)}
	var espaco, outro pgtype.UUID
	m.inserir(t, &espaco, `INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Jurídico', 'a') RETURNING id`)
	m.inserir(t, &outro, `INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Financeiro', 'b') RETURNING id`)
	m.inserir(t, &m.lista, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Prazos', 'a') RETURNING id`, espaco)
	m.inserir(t, &m.outraLista, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Contas', 'a') RETURNING id`, outro)
	status := `INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	m.inserir(t, &m.aberto, status, espaco, "Aberto", "nao_iniciado", 0)
	m.inserir(t, &m.fazendo, status, espaco, "Fazendo", "ativo", 1)
	m.inserir(t, &m.feito, status, espaco, "Feito", "fechado", 2)
	m.inserir(t, &m.statusDeFora, status, outro, "Novo", "nao_iniciado", 0)
	m.inserir(t, &m.pronto, status, outro, "Pronto", "ativo", 1)
	tag := `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome) VALUES ($1, $2, 'Urgente') RETURNING id`
	m.inserir(t, &m.tag, tag, espaco)
	m.inserir(t, &m.tagDeFora, tag, outro)
	pessoa := `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo)
		VALUES ($1, uuidv7() || '@teste.br', 'Pessoa', 'atendente', 'x', $2) RETURNING id`
	m.inserir(t, &m.ana, pessoa, true)
	m.inserir(t, &m.bia, pessoa, true)
	m.inserir(t, &m.saiu, pessoa, false)
	m.inserir(t, &m.tarefa, `INSERT INTO tarefas (tenant_id, descricao, prioridade, origem, lista_id, status_id, ordem)
		VALUES ($1, 'Contestação', 'media', 'pessoa', $2, $3, 'a') RETURNING id`, m.lista, m.aberto)
	return m
}

func (m mesa) inserir(t *testing.T, dst *pgtype.UUID, sql string, args ...any) {
	t.Helper()
	if err := m.ex.pool.QueryRow(t.Context(), sql, append([]any{m.tenant}, args...)...).Scan(dst); err != nil {
		t.Fatal(err)
	}
}

// rodar executa a ação na tarefa como o motor faz: contexto marcado por regra e alvo tarefa.
func (m mesa) rodar(t *testing.T, c Config) Resultado {
	t.Helper()
	ctx := m.contexto(t)
	ctx.AlvoTipo, ctx.TarefaID, ctx.ConversaID, ctx.ContatoID = gatilho.AlvoTarefa, m.tarefa, pgtype.UUID{}, pgtype.UUID{}
	r, err := m.ex.Executar(gatilho.PorRegra(t.Context()), ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (m mesa) texto(t *testing.T, sql string) string {
	t.Helper()
	var s string
	if err := m.ex.pool.QueryRow(t.Context(), sql, m.tarefa).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// Cada ação muda a tarefa, e o histórico e os eventos saem com fonte automacao e sem autor.
func TestAcoesDeTarefaMudamATarefa(t *testing.T) {
	m := novaMesa(t)
	esperar(t, m.rodar(t, Config{Tipo: MudarStatus, StatusID: m.fazendo}), Sucesso, "")
	esperar(t, m.rodar(t, Config{Tipo: DefinirResponsavel, Modo: "adicionar", UsuarioIDs: []pgtype.UUID{m.ana, m.bia}}), Sucesso, "")
	esperar(t, m.rodar(t, Config{Tipo: DefinirResponsavel, Modo: "remover", UsuarioIDs: []pgtype.UUID{m.ana}}), Sucesso, "")
	esperar(t, m.rodar(t, Config{Tipo: DefinirPrioridade, Prioridade: "urgente"}), Sucesso, "")
	esperar(t, m.rodar(t, Config{Tipo: PorTag, TagID: m.tag}), Sucesso, "")
	esperar(t, m.rodar(t, Config{Tipo: Comentar, Texto: "Prazo chegando"}), Sucesso, "")
	got := m.texto(t, `SELECT t.status_id::text || ' ' || t.prioridade || ' ' || t.responsavel_id::text || ' ' ||
		(SELECT count(*) FROM tarefas_tags g WHERE g.tarefa_id = t.id)::text FROM tarefas t WHERE t.id = $1`)
	if quero := m.fazendo.String() + " urgente " + m.bia.String() + " 1"; got != quero {
		t.Errorf("tarefa = %s, quero %s", got, quero)
	}
	esperar(t, m.rodar(t, Config{Tipo: TirarTag, TagID: m.tag}), Sucesso, "")
	esperar(t, m.rodar(t, Config{Tipo: MoverLista, ListaID: m.outraLista}), Sucesso, "")
	if got := m.texto(t, `SELECT lista_id::text || ' ' || status_id::text FROM tarefas WHERE id = $1`); got != m.outraLista.String()+" "+m.pronto.String() {
		t.Errorf("mover = %s: o status do mesmo grupo no destino", got)
	}
	campos := m.texto(t, `SELECT string_agg(DISTINCT campo, ',' ORDER BY campo) || ' ' || string_agg(DISTINCT fonte, ',') ||
		' ' || count(autor_id)::text FROM tarefas_historico WHERE tarefa_id = $1`)
	if campos != "listaId,prioridade,responsaveis,status,statusId,tags automacao 0" {
		t.Errorf("histórico = %s", campos)
	}
	fontes := m.texto(t, `SELECT string_agg(DISTINCT dados->>'fonte', ',') FROM eventos WHERE dados->>'tarefaId' = $1::text`)
	comentario := m.texto(t, `SELECT texto || ' ' || (autor_id IS NULL)::text FROM tarefas_comentarios WHERE tarefa_id = $1`)
	if fontes != "automacao" || comentario != "(Automação: Boas-vindas) Prazo chegando true" {
		t.Errorf("fontes dos eventos = %s, comentário = %s", fontes, comentario)
	}
}

// O alvo que não vale mais deixa a ação pulada com motivo; a tarefa apagada também.
func TestAcaoDeTarefaComAlvoInvalidoPula(t *testing.T) {
	m := novaMesa(t)
	esperar(t, m.rodar(t, Config{Tipo: MudarStatus, StatusID: m.statusDeFora}), Pulada, MotivoStatusForaDaLista)
	esperar(t, m.rodar(t, Config{Tipo: DefinirResponsavel, Modo: "adicionar", UsuarioIDs: []pgtype.UUID{m.saiu}}), Pulada, MotivoForaDaEquipe)
	esperar(t, m.rodar(t, Config{Tipo: PorTag, TagID: m.tagDeFora}), Pulada, MotivoTagForaDoEspaco)
	m.sql(t, `DELETE FROM listas WHERE id = $1`, m.outraLista)
	esperar(t, m.rodar(t, Config{Tipo: MoverLista, ListaID: m.outraLista}), Pulada, MotivoListaSumiu)
	if n := m.texto(t, `SELECT count(*)::text FROM tarefas_historico WHERE tarefa_id = $1`); n != "0" {
		t.Errorf("histórico = %s, quero nada gravado", n)
	}
	m.sql(t, `DELETE FROM tarefas WHERE id = $1`, m.tarefa)
	esperar(t, m.rodar(t, Config{Tipo: DefinirPrioridade, Prioridade: "alta"}), Pulada, MotivoSemTarefa)
	esperar(t, m.rodar(t, Config{Tipo: Comentar, Texto: "x"}), Pulada, MotivoSemTarefa)
}

// Ao salvar, os ids são conferidos no escritório: o de outro tenant é 422 com o campo.
func TestValidarAcoesDeTarefa(t *testing.T) {
	a, b := novaMesa(t), novaMesa(t)
	casos := map[string]struct {
		c     Config
		campo string
	}{
		"status ok":           {Config{Tipo: MudarStatus, StatusID: a.feito}, ""},
		"status do B":         {Config{Tipo: MudarStatus, StatusID: b.feito}, "statusId"},
		"sem status":          {Config{Tipo: MudarStatus}, "statusId"},
		"lista do B":          {Config{Tipo: MoverLista, ListaID: b.lista}, "listaId"},
		"tag do B":            {Config{Tipo: TirarTag, TagID: b.tag}, "tagId"},
		"tag ok":              {Config{Tipo: PorTag, TagID: a.tag}, ""},
		"pessoa do B":         {Config{Tipo: DefinirResponsavel, Modo: "adicionar", UsuarioIDs: []pgtype.UUID{b.ana}}, "usuarioIds"},
		"pessoa que saiu":     {Config{Tipo: DefinirResponsavel, Modo: "substituir", UsuarioIDs: []pgtype.UUID{a.saiu}}, "usuarioIds"},
		"repetida":            {Config{Tipo: DefinirResponsavel, Modo: "adicionar", UsuarioIDs: []pgtype.UUID{a.ana, a.ana}}, "usuarioIds"},
		"substituir por nada": {Config{Tipo: DefinirResponsavel, Modo: "substituir"}, ""},
		"sem modo":            {Config{Tipo: DefinirResponsavel, UsuarioIDs: []pgtype.UUID{a.ana}}, "modo"},
		"prioridade vazia":    {Config{Tipo: DefinirPrioridade}, "prioridade"},
		"comentário longo":    {Config{Tipo: Comentar, Texto: string(make([]rune, 2001))}, "texto"},
	}
	for nome, c := range casos {
		err := a.ex.Validar(t.Context(), a.tenant, c.c)
		invalida, ok := errors.AsType[*ErrInvalida](err)
		if (c.campo == "" && err != nil) || (c.campo != "" && (!ok || invalida.Campo != c.campo)) {
			t.Errorf("%s: err = %v", nome, err)
		}
	}
}
