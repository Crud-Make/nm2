package conhecimento

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 091, itens 3, 4 e 8: o Markdown do ClickUp grava tarefa_id em cada trecho, a credencial vai mascarada e a
// auditoria conta só o escritório dela.
func TestIndexar_TarefaIDECredencialEAuditoria(t *testing.T) {
	b := novaBase(t)
	texto := espacoClickUp + "\n### Acesso ao PJe (x1y2z3w45)\nSenha: Segredo@123\n"
	b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, texto)
	if ids := tarefaIDsGravadas(t, b); !slices.Equal(ids, []string{"", "86adx58y4", "17tkhj545cb", "x1y2z3w45"}) {
		t.Fatalf("tarefa_ids = %q", ids)
	}

	// Um trecho antigo (gravado antes da máscara) com o valor: a auditoria conta, sem devolver o valor.
	if _, err := b.pool.Exec(t.Context(), `UPDATE trechos_conhecimento SET conteudo = conteudo || ' token=abc123XYZ'
		WHERE tenant_id = $1 AND tarefa_id = '86adx58y4'`, b.a.TenantID); err != nil {
		t.Fatal(err)
	}
	a, err := b.s.Auditar(t.Context(), b.a.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	conferirAuditoria(t, a)
	outro, err := b.s.Auditar(t.Context(), b.b.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	if outro.Trechos != 0 || outro.TrechosComCredencial != 0 || len(outro.FontesPorEstado) != 0 {
		t.Fatalf("auditoria do outro escritório vazou: %+v", outro)
	}
}

// tarefaIDsGravadas lê o tarefa_id dos trechos do escritório A, falhando se algum foi gravado com credencial.
func tarefaIDsGravadas(t *testing.T, b base) []string {
	t.Helper()
	rows, err := b.pool.Query(t.Context(), `SELECT coalesce(tarefa_id, ''), conteudo FROM trechos_conhecimento
		WHERE tenant_id = $1 ORDER BY posicao`, b.a.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id, conteudo string
		if err := rows.Scan(&id, &conteudo); err != nil {
			t.Fatal(err)
		}
		if TemCredencial(conteudo) {
			t.Errorf("trecho gravado com credencial: %q", conteudo)
		}
		ids = append(ids, id)
	}
	return ids
}

func conferirAuditoria(t *testing.T, a Auditoria) {
	t.Helper()
	if a.Trechos != 4 || a.TrechosComTarefa != 3 || a.TarefasDistintas != 3 || a.TrechosComCredencial != 1 ||
		!slices.Equal(a.FontesComCredencial, []string{"Drive · espacos/12/006.md"}) || a.InternasEmAgente != 0 ||
		a.FontesPorEstado[estadoPronta] != 1 {
		t.Fatalf("auditoria = %+v", a)
	}
}

// Spec 091, item 9, e spec 105, item 5: fonte do fragmentador antigo, do Drive ou enviada à mão, volta para a fila mesmo
// com o mesmo hash; com os mesmos trechos, a versão ativa é confirmada sem embedding. A do fragmentador atual e a lida
// em parte não voltam.
func TestRefragmentar_TodaOrigemNoFragmentadorAntigo(t *testing.T) {
	b := novaBase(t)
	antiga := b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, espacoClickUp)
	atual := b.indexada(t, b.a, "Drive · espacos/12/007.md", tipoDocumento, espacoClickUp)
	outra := b.indexada(t, b.a, "Manual", tipoDocumento, espacoClickUp)
	parcial := b.indexada(t, b.a, "Preços", tipoDocumento, espacoClickUp)
	if _, err := b.pool.Exec(t.Context(), `UPDATE versoes_conhecimento SET fragmentador = $2 WHERE fonte_id = $1`,
		parcial, -fragmentadorAtual); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(t.Context(), `UPDATE versoes_conhecimento v SET fragmentador = 1 FROM fontes_conhecimento f
		WHERE f.tenant_id = v.tenant_id AND f.versao_ativa_id = v.id AND f.id = ANY($1)`,
		[]any{antiga, outra}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.Refragmentar(t.Context(), 1000); err != nil {
		t.Fatal(err)
	}
	if a, o := b.estado(t, b.a, antiga), b.estado(t, b.a, outra); a != estadoIndexando || o != estadoIndexando {
		t.Fatalf("a antiga do Drive ficou %s e a enviada à mão, %s", a, o)
	}
	if b.estado(t, b.a, atual) != estadoPronta || b.estado(t, b.a, parcial) != estadoPronta {
		t.Fatal("refragmentou fonte que não devia")
	}
	antes := b.falso.chamadas.Load()
	if err := b.s.Indexar(t.Context(), b.a.TenantID, antiga); err != nil {
		t.Fatal(err)
	}
	f, err := lerFonte(t.Context(), b.pool, b.a.TenantID, antiga)
	if err != nil {
		t.Fatal(err)
	}
	if b.falso.chamadas.Load() != antes || f.Estado != estadoPronta || f.FragmentadorAtivo != fragmentadorAtual {
		t.Fatalf("reindexação: estado %s, fragmentador %d", f.Estado, f.FragmentadorAtivo)
	}
}

// Spec 091, 3ª rodada: o export com marcador grava o tarefa_id de cada trecho pelo marcador, sem o marcador e sem a
// credencial no conteúdo (ID "pin…" incluído); a fonte do Drive no fragmentador 3 volta para a fila e refaz os trechos.
func TestIndexar_TarefaIDPeloMarcadorERefragmentar(t *testing.T) {
	b := novaBase(t)
	texto := exportClickUp + "<!-- registro-clickup:pinx8k2a -->\n#### Acesso ao PJe\nsenha: Segredo@123\n"
	fonte := b.indexada(t, b.a, "Drive · clientes/exemplo.md", tipoDocumento, texto)
	quero := []string{"", "86adx58y4", "86akgu78y", "pinx8k2a"}
	if ids := tarefaIDsAtivos(t, b, fonte); !slices.Equal(ids, quero) {
		t.Fatalf("tarefa_ids = %q", ids)
	}
	if _, err := b.pool.Exec(t.Context(), `UPDATE versoes_conhecimento v SET fragmentador = 3 FROM fontes_conhecimento f
		WHERE f.tenant_id = v.tenant_id AND f.versao_ativa_id = v.id AND f.id = $1`, fonte); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(t.Context(), `UPDATE trechos_conhecimento SET tarefa_id = NULL WHERE tenant_id = $1`, b.a.TenantID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.Refragmentar(t.Context(), 1000); err != nil {
		t.Fatal(err)
	}
	if e := b.estado(t, b.a, fonte); e != estadoIndexando {
		t.Fatalf("a fonte no fragmentador 3 ficou %s", e)
	}
	if err := b.s.Indexar(t.Context(), b.a.TenantID, fonte); err != nil {
		t.Fatal(err)
	}
	if ids := tarefaIDsAtivos(t, b, fonte); !slices.Equal(ids, quero) {
		t.Fatalf("depois de refragmentar, tarefa_ids = %q", ids)
	}
}

// tarefaIDsAtivos lê o tarefa_id dos trechos da versão ativa da fonte, falhando se algum tem credencial ou marcador.
func tarefaIDsAtivos(t *testing.T, b base, fonte pgtype.UUID) []string {
	t.Helper()
	rows, err := b.pool.Query(t.Context(), `SELECT coalesce(t.tarefa_id, ''), t.conteudo FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
		WHERE f.tenant_id = $1 AND f.id = $2 ORDER BY t.posicao`, b.a.TenantID, fonte)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id, conteudo string
		if err := rows.Scan(&id, &conteudo); err != nil {
			t.Fatal(err)
		}
		if TemCredencial(conteudo) || strings.Contains(conteudo, "registro-clickup") || strings.Contains(conteudo, "Segredo@123") {
			t.Errorf("trecho gravado com credencial ou marcador: %q", conteudo)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return ids
}
