package importada

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// tarefaDoNM grava como a tela: a tarefa de Ana num espaço novo, com dois comentários (um com senha) e uma mudança.
func tarefaDoNM(t *testing.T, pool *pgxpool.Pool, tenant, ana pgtype.UUID, espaco, titulo string) (tarefa pgtype.UUID) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), `WITH es AS (INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, $2, $2) RETURNING id),
		li AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Contratos', 'a' FROM es RETURNING id),
		st AS (INSERT INTO status_tarefa (tenant_id, lista_id, nome, grupo, ordem) SELECT $1, id, 'em revisão', 'ativo', 1 FROM li
			RETURNING lista_id, id),
		ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, status, prioridade)
			SELECT $1, $3, 'pessoa', lista_id, id, 'em_andamento', 'alta' FROM st RETURNING id),
		re AS (INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) SELECT $1, id, $4 FROM ta)
		SELECT id FROM ta`, tenant, espaco, titulo, ana).Scan(&tarefa); err != nil {
		t.Fatal(err)
	}
	importadateste.Gravar(t, pool, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em) VALUES
		($1, $2, $3, 'Falei com a cliente.', '2026-12-01T10:00:00Z'), ($1, $2, $3, 'Portal: senha: Segredo@123', '2026-12-02T10:00:00Z')`,
		tenant, tarefa, ana)
	importadateste.Gravar(t, pool, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, autor_id, fonte)
		VALUES ($1, $2, 'prioridade', '"media"', '"alta"', $3, 'pessoa')`, tenant, tarefa, ana)
	return tarefa
}

// Spec 115, item 14c: a tarefa que nasceu no NM, pelo UUID do link, volta com os comentários em ordem, quem fez cada mudança e a
// senha mascarada, sem link nem aviso do ClickUp.
func TestVerTarefa_NascidaNoNM(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	id := tarefaDoNM(t, pool, tenant, ana, "Cível", "Revisar o contrato")
	r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, id.String())
	if err != nil || r.ID != id.String() || len(r.NoNM) != 1 || len(r.NoAcervo) != 0 || len(r.Avisos) != 0 {
		t.Fatalf("err=%v registro=%+v", err, r)
	}
	nm := r.NoNM[0]
	if nm.Link != "/tarefas?aberto="+id.String() || nm.Titulo != "Revisar o contrato" || nm.Status != "em revisão" || nm.Espaco != "Cível" ||
		nm.Lista != "Contratos" || !slices.Equal(nm.Responsaveis, []string{"Ana Souza"}) || nm.Origem != origensNoNM[3] {
		t.Errorf("metadados = %+v", nm)
	}
	if c := nm.Comentarios; len(c) != 2 || c[0].Texto != "Falei com a cliente." || c[0].Autor != "Ana Souza" || !strings.HasPrefix(c[1].Texto, "Portal: senha: ") {
		t.Errorf("comentários = %+v", c)
	}
	if h := nm.Historico; len(h) != 1 || h[0].Campo != "prioridade" || h[0].Autor != "Ana Souza" || h[0].Depois != `"alta"` {
		t.Errorf("histórico = %+v", h)
	}
	if b, err := json.Marshal(r); err != nil || strings.Contains(string(b), "Segredo@123") || strings.Contains(string(b), "linkClickUp") {
		t.Errorf("ao modelo: %s, %v", b, err)
	}
}

// Espaço privado (055-A1) pelo UUID, na tarefa do NM e na importada: quem não vê, o outro escritório e o UUID que não existe
// recebem o mesmo "não encontrada", mesmo com o texto dela no acervo.
func TestVerTarefa_PeloIDDoNMEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	daqui, doClickUp := tarefaDoNM(t, pool, tenant, ana, "Cível", "Revisar"), importadateste.TarefaImportada(t, pool, tenant, ana, "86adx58y4")
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · 006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir.")
	membro, fora := importadateste.Atendente(t, pool, tenant), importadateste.Atendente(t, pool, tenant)
	outro, _ := importadateste.EscritorioDoClickUp(t, pool)
	if r, err := Ler(t.Context(), pool, fora, daqui.String()); err != nil || len(r.NoNM) != 1 {
		t.Fatalf("espaço aberto: %+v, %v", r, err)
	}
	importadateste.Gravar(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1`, tenant)
	importadateste.Gravar(t, pool, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM espacos WHERE tenant_id = $1`,
		tenant, membro.UsuarioID)
	for nome, c := range map[string]struct {
		quem sessao.Identidade
		ve   bool
	}{
		"admin":             {sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, true},
		"gestor":            {sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}, true},
		"membro":            {membro, true},
		"atendente de fora": {fora, false},
		"outro escritório":  {sessao.Identidade{TenantID: outro, Papel: sessao.Admin}, false},
	} {
		for _, id := range []pgtype.UUID{daqui, doClickUp} {
			r, err := Ler(t.Context(), pool, c.quem, id.String())
			if c.ve && (err != nil || len(r.NoNM) != 1) || !c.ve && (!errors.Is(err, acervo.ErrTarefaNaoEncontrada) || r.ID != "") {
				t.Errorf("%s: %+v, %v", nome, r, err)
			}
		}
	}
	if _, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "0192f0a1-7c3e-7000-8000-000000000001"); !errors.Is(err, acervo.ErrTarefaNaoEncontrada) {
		t.Errorf("UUID que não existe: %v", err)
	}
}

// A importada pelo UUID traz o que o ID do ClickUp traz: o texto do acervo, o link de lá e o aviso, pelos dois caminhos.
func TestVerTarefa_ImportadaPeloIDDoNM(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	admin := sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}
	doMapa := importadateste.TarefaImportada(t, pool, tenant, ana, "86adx58y4")
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · 006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir.")
	var doMarkdown pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'Do Markdown', 'importacao', 'clickup:86markdown', 'Importada') RETURNING id`, tenant).Scan(&doMarkdown); err != nil {
		t.Fatal(err)
	}
	r, err := Ler(t.Context(), pool, admin, doMapa.String())
	if err != nil || len(r.NoNM) != 1 || len(r.NoAcervo) != 1 || r.NoAcervo[0].Registro != nil || r.LinkClickUp != "https://app.clickup.com/t/86adx58y4" ||
		!slices.Equal(r.Avisos, []string{avisoHistoricoClickUp}) {
		t.Errorf("do mapa: %+v, %v", r, err)
	}
	r, err = Ler(t.Context(), pool, admin, doMarkdown.String())
	if err != nil || len(r.NoNM) != 1 || r.LinkClickUp != "https://app.clickup.com/t/86markdown" {
		t.Errorf("do Markdown: %+v, %v", r, err)
	}
}

// A mudança que cita tarefa de espaço privado sai como na Atividade da tela: quem não a vê não lê o título dela.
func TestVerTarefa_HistoricoSemTituloDeEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	aberta, privada := tarefaDoNM(t, pool, tenant, ana, "Cível", "Revisar"), tarefaDoNM(t, pool, tenant, ana, "Sócios", "Acordo sigiloso")
	importadateste.Gravar(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1 AND nome = 'Sócios'`, tenant)
	importadateste.Gravar(t, pool, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, autor_id, fonte)
		VALUES ($1, $2, 'esperaPor', jsonb_build_object('id', $3::uuid, 'descricao', 'Acordo sigiloso'), $4, 'pessoa')`, tenant, aberta, privada, ana)
	for nome, c := range map[string]struct {
		quem sessao.Identidade
		ve   bool
	}{"atendente de fora": {importadateste.Atendente(t, pool, tenant), false}, "gestor": {sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}, true}} {
		r, err := Ler(t.Context(), pool, c.quem, aberta.String())
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(r)
		if strings.Contains(string(b), "Acordo sigiloso") != c.ve || strings.Contains(string(b), privada.String()) != c.ve || strings.Contains(string(b), "semAcesso") == c.ve {
			t.Errorf("%s leu %s", nome, b)
		}
	}
}
