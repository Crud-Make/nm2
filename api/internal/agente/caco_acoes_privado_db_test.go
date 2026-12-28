package agente

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// acoesDoCaco é um escritório com o espaço privado (um membro), as tarefas e uma ação do Caco por caso, pelo resumo.
type acoesDoCaco struct {
	pool                 *pgxpool.Pool
	tenant, privada      pgtype.UUID
	membro, fora, gestor sessao.Identidade
	acoes                map[string]pgtype.UUID
}

func (a acoesDoCaco) id(t *testing.T, sql string, args ...any) (id pgtype.UUID) {
	t.Helper()
	if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func novasAcoesDoCaco(t *testing.T) acoesDoCaco {
	t.Helper()
	a := acoesDoCaco{pool: testebanco.Pool(t), acoes: map[string]pgtype.UUID{}}
	a.tenant = a.id(t, `INSERT INTO tenants (nome) VALUES ('t') RETURNING id`)
	pessoa := func(p sessao.Papel) sessao.Identidade {
		return sessao.Identidade{TenantID: a.tenant, Papel: p, UsuarioID: a.id(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', 'P', $2, 'h') RETURNING id`, a.tenant, string(p))}
	}
	a.membro, a.fora, a.gestor = pessoa(sessao.Atendente), pessoa(sessao.Atendente), pessoa(sessao.Gestor)
	naLista := func(nome string, privado bool) pgtype.UUID {
		return a.id(t, `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, $2, $3, $2) RETURNING id),
			m AS (INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $4 FROM e),
			l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'L', 'a' FROM e RETURNING id)
			INSERT INTO tarefas (tenant_id, descricao, origem, lista_id) SELECT $1, 'x', 'pessoa', id FROM l RETURNING id`,
			a.tenant, nome, privado, a.membro.UsuarioID)
	}
	a.privada = naLista("socios", true)
	aberta := naLista("aberto", false)
	solta := a.id(t, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'x', 'pessoa') RETURNING id`, a.tenant)
	acao := func(resumo, tipo, alvo string, criado pgtype.UUID) {
		a.acoes[resumo] = a.id(t, `INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, alvo, chave, resumo, criado_id, responsavel_anterior)
			VALUES ($1, uuidv7(), $2, $3, uuidv7()::text, $4, $5, $6) RETURNING id`, a.tenant, tipo, alvo, resumo, criado, a.membro.UsuarioID)
	}
	acao("criou privada", "criar_tarefa", "prazo 1", a.privada)
	acao("atribuiu privada", "atribuir_responsavel", a.privada.String(), a.privada)
	acao("avisou da privada", "avisar", a.privada.String(), pgtype.UUID{})
	// o alvo sem hífen, como o modelo pode mandar: quem decide é o criado_id
	acao("ligou privada", "vincular_tarefa_a_pasta", strings.ReplaceAll(a.privada.String(), "-", ""), a.privada)
	acao("ligou apagada", "vincular_tarefa_a_pasta", "prazo 6", a.id(t, `SELECT uuidv7()`))
	acao("ligou aberta", "vincular_tarefa_a_pasta", aberta.String(), aberta)
	acao("criou apagada", "criar_tarefa", "prazo 2", a.id(t, `SELECT uuidv7()`))
	acao("propôs tarefa", "criar_tarefa", "prazo 3", pgtype.UUID{})
	acao("propôs sobre a aberta", "criar_tarefa", aberta.String(), pgtype.UUID{})
	acao("propôs sobre a privada", "criar_tarefa", a.privada.String(), pgtype.UUID{})
	acao("propôs do documento, antiga", "criar_tarefa", "doc:0123456789ab:0", pgtype.UUID{})
	acao("propôs antiga", "criar_tarefa", "prazo 5", pgtype.UUID{})
	acao("atribuiu sem registro", "atribuir_responsavel", solta.String(), pgtype.UUID{})
	acao("criou aberta", "criar_tarefa", "prazo 4", aberta)
	acao("atribuiu solta", "atribuir_responsavel", solta.String(), solta)
	acao("avisou de prazo", "avisar", "01a2ba93-9f06-7391-94d6-a2026516a590", pgtype.UUID{})
	acao("corrigiu campo", "editar_campo", "telefone", pgtype.UUID{})
	// antes de 29/12/2026 a rodada do Caco ainda podia ter lido tarefa privada
	if _, err := a.pool.Exec(t.Context(), `UPDATE caco_acoes SET criada_em = CASE WHEN resumo LIKE '%antiga' THEN timestamptz '2026-12-01'
		ELSE greatest(criada_em, '2026-12-30') END WHERE tenant_id = $1`, a.tenant); err != nil {
		t.Fatal(err)
	}
	return a
}

func (a acoesDoCaco) pedir(t *testing.T, h http.HandlerFunc, quem sessao.Identidade, id pgtype.UUID) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), quem), http.MethodPost, "/", nil)
	r.SetPathValue("id", id.String())
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

var (
	acoesParaTodos = []string{"atribuiu solta", "avisou de prazo", "corrigiu campo", "criou aberta", "ligou aberta", "propôs tarefa",
		"propôs sobre a aberta", "propôs do documento, antiga"}
	acoesDaPrivada  = []string{"atribuiu privada", "avisou da privada", "criou privada", "ligou privada", "propôs sobre a privada"}
	acoesDaApagadas = []string{"criou apagada", "ligou apagada", "atribuiu sem registro", "propôs antiga"}
)

func ordenadas(partes ...[]string) []string { r := slices.Concat(partes...); slices.Sort(r); return r }

// Ação sobre tarefa de espaço privado (055-A1) só aparece a quem vê a tarefa; a de tarefa que não existe mais e a
// proposta antiga, de que não se sabe o que citou, só a gestor e admin; as outras seguem para todos.
func TestCacoListar_EspacoPrivado(t *testing.T) {
	a := novasAcoesDoCaco(t)
	admin := sessao.Identidade{TenantID: a.tenant, Papel: sessao.Admin}
	outro := sessao.Identidade{TenantID: a.id(t, `INSERT INTO tenants (nome) VALUES ('b') RETURNING id`), Papel: sessao.Admin}
	todas := ordenadas(acoesParaTodos, acoesDaPrivada, acoesDaApagadas)
	for _, c := range []struct {
		nome string
		quem sessao.Identidade
		quer []string
	}{
		{"admin", admin, todas}, {"gestor", a.gestor, todas}, {"membro", a.membro, ordenadas(acoesParaTodos, acoesDaPrivada)},
		{"de fora", a.fora, ordenadas(acoesParaTodos)}, {"outro escritório", outro, nil},
	} {
		w := a.pedir(t, cacoListar(a.pool), c.quem, pgtype.UUID{})
		var corpo struct{ Itens []cacoAcaoJSON }
		if err := json.Unmarshal(w.Body.Bytes(), &corpo); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", c.nome, w.Code, w.Body)
		}
		var viu []string
		for _, i := range corpo.Itens {
			viu = append(viu, i.Resumo)
		}
		if slices.Sort(viu); !slices.Equal(viu, c.quer) {
			t.Errorf("%s vê %q, quer %q", c.nome, viu, c.quer)
		}
	}
}

// Desfazer ação de tarefa que a pessoa não vê é o mesmo 404 da ação que não existe, também a já desfeita, e nada muda.
func TestCacoDesfazer_EspacoPrivado(t *testing.T) {
	a := novasAcoesDoCaco(t)
	desfazer := cacoDesfazer(a.pool)
	outro := sessao.Identidade{TenantID: a.id(t, `INSERT INTO tenants (nome) VALUES ('b') RETURNING id`), Papel: sessao.Admin}
	inexistente := a.pedir(t, desfazer, a.fora, a.id(t, `SELECT uuidv7()`))
	negar := func(quem sessao.Identidade, resumos ...string) {
		t.Helper()
		for _, resumo := range resumos {
			w := a.pedir(t, desfazer, quem, a.acoes[resumo])
			if w.Code != http.StatusNotFound || w.Body.String() != inexistente.Body.String() {
				t.Errorf("%s: %d %s, quer o 404 da inexistente", resumo, w.Code, w.Body)
			}
		}
	}
	negar(a.fora, "criou privada", "atribuiu privada", "avisou da privada", "ligou privada", "ligou apagada", "criou apagada", "propôs sobre a privada", "propôs antiga")
	negar(outro, "criou privada", "atribuiu privada", "ligou privada", "criou aberta")
	var desfeitas, tarefas int
	if err := a.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM caco_acoes WHERE tenant_id = $1 AND desfeita_em IS NOT NULL),
		(SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND responsavel_id IS NULL)`, a.tenant).Scan(&desfeitas, &tarefas); err != nil ||
		desfeitas != 0 || tarefas != 3 {
		t.Fatalf("desfeitas = %d, tarefas intactas = %d, %v", desfeitas, tarefas, err)
	}
	if w := a.pedir(t, desfazer, a.fora, a.acoes["atribuiu solta"]); w.Code != http.StatusNoContent {
		t.Errorf("de fora, tarefa sem lista: %d %s", w.Code, w.Body)
	}
	if w := a.pedir(t, desfazer, a.fora, a.acoes["propôs tarefa"]); w.Code != http.StatusNoContent {
		t.Errorf("de fora, proposta sem tarefa: %d %s", w.Code, w.Body)
	}
	if w := a.pedir(t, desfazer, a.membro, a.acoes["atribuiu privada"]); w.Code != http.StatusNoContent {
		t.Errorf("membro: %d %s", w.Code, w.Body)
	}
	if w := a.pedir(t, desfazer, a.membro, a.acoes["atribuiu privada"]); w.Code != http.StatusConflict {
		t.Errorf("membro repetindo: %d, quer 409", w.Code)
	}
	negar(a.fora, "atribuiu privada")
	if w := a.pedir(t, desfazer, a.gestor, a.acoes["criou privada"]); w.Code != http.StatusNoContent {
		t.Errorf("gestor: %d %s", w.Code, w.Body)
	}
	admin := sessao.Identidade{TenantID: a.tenant, Papel: sessao.Admin}
	if w := a.pedir(t, desfazer, admin, a.acoes["criou aberta"]); w.Code != http.StatusNoContent {
		t.Errorf("admin: %d %s", w.Code, w.Body)
	}
}
