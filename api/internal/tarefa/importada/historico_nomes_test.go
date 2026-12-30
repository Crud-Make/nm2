package importada

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// apagado é o id que o histórico guardou e não existe mais.
const apagado = "0192f0a1-7c3e-7000-8000-00000000dead"

// idDe roda o INSERT ou SELECT e devolve o id em texto.
func idDe(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (id string) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// mudou grava uma linha do histórico; vazio é nulo.
func mudou(t *testing.T, pool *pgxpool.Pool, tenant, tarefa pgtype.UUID, campo, antes, depois string) {
	t.Helper()
	importadateste.Gravar(t, pool, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte, em)
		VALUES ($1, $2, $3, nullif($4, '')::jsonb, nullif($5, '')::jsonb, 'pessoa', clock_timestamp())`, tenant, tarefa, campo, antes, depois)
}

// frases são as mudanças como o Caco as lê, da mais antiga à mais nova, e a resposta inteira que vai ao modelo.
func frases(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, tarefa pgtype.UUID) (fs []string, resposta string) {
	t.Helper()
	r, err := Ler(t.Context(), pool, quem, tarefa.String())
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range r.NoNM[0].Historico {
		fs = append(fs, h.Mudanca)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return fs, strings.ReplaceAll(string(b), r.NoNM[0].Link, "")
}

// Spec 115, item 14c: a mudança sai pelo nome, com o rótulo da tela; o que foi apagado diz isso, a pessoa de outro escritório não
// aparece, a senha não sai e não sobra UUID fora do link.
func TestHistorico_NomesNoLugarDosIDs(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, usuario := importadateste.EscritorioDoClickUp(t, pool)
	outro, _ := importadateste.EscritorioDoClickUp(t, pool)
	tarefa := tarefaDoNM(t, pool, tenant, usuario, "Cível", "Revisar o contrato")
	pessoa := `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo) VALUES ($1, uuidv7()::text || '@x.com', $2, 'atendente', 'h', $3) RETURNING id`
	ana, joao, alheia := usuario.String(), idDe(t, pool, pessoa, tenant, "João Lima", false), idDe(t, pool, pessoa, outro, "Pessoa Alheia", true)
	lista := idDe(t, pool, `SELECT lista_id FROM tarefas WHERE tenant_id = $1 AND id = $2`, tenant, tarefa)
	revisao := idDe(t, pool, `SELECT status_id FROM tarefas WHERE tenant_id = $1 AND id = $2`, tenant, tarefa)
	concluido := idDe(t, pool, `INSERT INTO status_tarefa (tenant_id, lista_id, nome, grupo, ordem) VALUES ($1, $2, 'Concluído', 'fechado', 2) RETURNING id`, tenant, lista)
	tag := idDe(t, pool, `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome) SELECT $1, espaco_id, 'mutirão' FROM listas WHERE id = $2 RETURNING id`, tenant, lista)
	tipo := idDe(t, pool, `INSERT INTO tipos_tarefa (tenant_id, nome) VALUES ($1, 'Petição') RETURNING id`, tenant)
	campo := func(nome, tipo, config string) string {
		return "campo:" + idDe(t, pool, `INSERT INTO campos (tenant_id, nome, tipo, config) VALUES ($1, $2, $3, $4) RETURNING id`, tenant, nome, tipo, config)
	}
	fase := campo("Fase", "lista_suspensa", `{"opcoes":[{"id":"`+ana+`","nome":"Recurso","cor":"#6b7280"}]}`)
	texto := func(s string) string { return `"` + s + `"` }
	lixeira := campo("Antigo", "texto", `{}`)
	importadateste.Gravar(t, pool, `UPDATE campos SET apagado_em = now() WHERE tenant_id = $1 AND nome = 'Antigo'`, tenant)
	casos := []struct{ campo, antes, depois, quer string }{
		{"statusId", texto(revisao), texto(concluido), "status: em revisão → Concluído"},
		{"statusId", texto(apagado), texto(revisao), "status: status removido → em revisão"},
		{"status", `"em_andamento"`, `"concluida"`, "andamento: em andamento → concluída"},
		{"responsaveis", "", `["` + ana + `"]`, "responsável: entrou Ana Souza"},
		{"responsaveis", `["` + ana + `"]`, `["` + joao + `"]`, "responsável: entrou João Lima; saiu Ana Souza"},
		{"responsaveis", `["` + joao + `"]`, `["` + joao + `","` + alheia + `"]`, "responsável: entrou pessoa removida"},
		{"observadores", `["` + ana + `","` + apagado + `"]`, "", "observador: saiu Ana Souza, pessoa removida"},
		{"tags", "", `["` + tag + `"]`, "tag: entrou mutirão"},
		{"listaId", texto(lista), texto(apagado), "lista: Contratos → lista removida"},
		{"tipoId", "", texto(tipo), "tipo: vazio → Petição"},
		{"prazo", "", `"2026-03-10T02:00:00Z"`, "prazo: vazio → 09/03/2026 23:00"},
		{"descricaoRica", "", `{"blocos":[{"id":"` + ana + `","tipo":"paragrafo","texto":"Ligar para o INSS"}]}`, "descrição: vazio → Ligar para o INSS"},
		{"recorrencia", "", `{"tipo":"semanal","intervalo":1}`, "recorrência: mudou"},
		{"contatoId", "", texto(apagado), "cliente: mudou"},
		{"estimativaMin", "30", "45", "estimativa: 30 min → 45 min"},
		{"tempo", "", `{"id":"` + apagado + `","usuarioId":"` + ana + `","duracaoSeg":1800}`, "tempo lançado: vazio → 30 min de Ana Souza"},
		{"campoNovoId", "", texto(apagado), "campoNovoId: vazio → item removido"},
		{fase, texto(ana), texto(apagado), "campo Fase: Recurso → opção removida"},
		{campo("Honorários", "moeda", `{"moeda":"BRL"}`), "123456789", "-99", "campo Honorários: R$ 1.234.567,89 → -R$ 0,99"},
		{campo("Vistoria", "data", `{}`), "", `{"data":"2026-03-10T03:00:00Z","comHora":false}`, "campo Vistoria: vazio → 10/03/2026"},
		{campo("Revisores", "pessoas", `{}`), "", `["` + ana + `"]`, "campo Revisores: entrou Ana Souza"},
		{campo("Senha do INSS", "texto", `{}`), "", `"Segredo do cofre"`, "campo Senha do INSS: mudou"},
		{campo("Acesso gov.br", "texto", `{}`), "", `"11122233344 / Segredo@1"`, "campo Acesso gov.br: vazio → 11122233344 / [CREDENCIAL_REMOVIDA]"},
		{lixeira, `"x"`, `"y"`, "campo removido: mudou"},
	}
	quer := []string{"prioridade: média → alta"} // a que o cenário já grava
	for _, c := range casos {
		mudou(t, pool, tenant, tarefa, c.campo, c.antes, c.depois)
		quer = append(quer, c.quer)
	}
	fs, resposta := frases(t, pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, tarefa)
	if len(fs) != len(quer) {
		t.Fatalf("%d mudanças, quer %d: %q", len(fs), len(quer), fs)
	}
	for i := range quer {
		if fs[i] != quer[i] {
			t.Errorf("mudança %d = %q, quer %q", i, fs[i], quer[i])
		}
	}
	if idGravado.MatchString(resposta) || strings.Contains(resposta, "Segredo") || strings.Contains(resposta, "Pessoa Alheia") {
		t.Errorf("ao modelo foi UUID, senha ou pessoa de outro escritório: %s", resposta)
	}
}

// A mudança que cita tarefa ou lista de espaço privado (055-A1), nas ligações, na tarefa de cima, na lista e no campo de relação:
// quem não vê o espaço não lê o título; o gestor lê.
func TestHistorico_LigadaDeEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	aberta, privada := tarefaDoNM(t, pool, tenant, ana, "Cível", "Revisar"), tarefaDoNM(t, pool, tenant, ana, "Sócios", "Acordo sigiloso")
	importadateste.Gravar(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1 AND nome = 'Sócios'`, tenant)
	importadateste.Gravar(t, pool, `UPDATE listas SET nome = 'Lista dos sócios' WHERE id = (SELECT lista_id FROM tarefas WHERE id = $1)`, privada)
	lista := idDe(t, pool, `SELECT lista_id FROM tarefas WHERE id = $1`, privada)
	relacao := idDe(t, pool, `INSERT INTO campos (tenant_id, nome, tipo) VALUES ($1, 'Ligadas', 'relacao') RETURNING id`, tenant)
	mudou(t, pool, tenant, aberta, "esperaPor", "", `{"id":"`+privada.String()+`","descricao":"Acordo sigiloso"}`)
	mudou(t, pool, tenant, aberta, "tarefaPaiId", "", `"`+privada.String()+`"`)
	mudou(t, pool, tenant, aberta, "listaId", `"`+lista+`"`, "")
	mudou(t, pool, tenant, aberta, "campo:"+relacao, "", `["`+privada.String()+`","`+aberta.String()+`"]`)
	for nome, c := range map[string]struct {
		quem sessao.Identidade
		quer []string
	}{
		"atendente de fora": {importadateste.Atendente(t, pool, tenant), []string{"espera por: vazio → (sem acesso)", "tarefa de cima: vazio → (sem acesso)",
			"lista: (sem acesso) → vazio", "campo Ligadas: entrou (sem acesso), Revisar"}},
		"gestor": {sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}, []string{"espera por: vazio → “Acordo sigiloso”",
			"tarefa de cima: vazio → Acordo sigiloso", "lista: Lista dos sócios → vazio", "campo Ligadas: entrou Acordo sigiloso, Revisar"}},
	} {
		fs, resposta := frases(t, pool, c.quem, aberta)
		if !slices.Equal(fs[1:], c.quer) || idGravado.MatchString(resposta) {
			t.Errorf("%s leu %q; quer %q, sem UUID: %s", nome, fs[1:], c.quer, resposta)
		}
	}
}
