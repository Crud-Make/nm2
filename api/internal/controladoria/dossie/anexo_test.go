package dossie

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// anexar põe um arquivo na tarefa, com quem o enviou (nulo na importação), e o leva também para a pasta da Maria.
func (c *cenario) anexar(t *testing.T, tarefa pgtype.UUID, nome string, quem any, em string) {
	t.Helper()
	midia := c.id(t, `WITH m AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome, enviado_por, criado_em)
		SELECT $1, $2, id, $3, $4::uuid, $5::timestamptz FROM m RETURNING midia_id`, tarefa, nome, quem, em)
	c.gravar(t, `INSERT INTO anexos_cliente (tenant_id, cliente_id, midia_id, nome, origem, criado_em)
		VALUES ($1, $2, $3, $4, 'importacao', '2026-12-05T13:00:00Z')`, c.maria, midia, nome)
}

// Spec 116, item 36: o anexo que alguém pôs na tarefa é providência; o que a importação gravou, não. O arquivo que a tarefa levou para a
// pasta conta uma vez, e o da tarefa que a pessoa não vê, só como documento da pasta.
func TestLer_AnexoNaTarefa(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	antes := c.ler(t, c.admin, "Maria Souza").Feito.Total
	privada := c.id(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, lista_id) VALUES ($1, $2, 'Combinar honorários', 'pessoa', $3) RETURNING id`,
		c.maria, c.lista(t, true))
	c.anexar(t, c.tarefa, "Laudo.pdf", c.ana, "2026-03-20T13:00:00Z")
	c.anexar(t, privada, "Contrato.pdf", c.ana, "2026-03-21T13:00:00Z")
	c.anexar(t, c.tarefa, "CNIS.pdf", nil, "2026-12-01T13:00:00Z")

	atendente := importadateste.Atendente(t, c.pool, c.tenant)
	for _, caso := range []struct {
		quem             string
		h                Historico
		ultima, contrato string
	}{
		{"admin", c.ler(t, c.admin, "Maria Souza"), "Na tarefa “Combinar honorários”, anexo: Contrato.pdf", "Na tarefa “Combinar honorários”, anexo: Contrato.pdf"},
		{"atendente", c.ler(t, atendente, "Maria Souza"), "Na tarefa “Protocolar o benefício”, anexo: Laudo.pdf", "Documento importado: Contrato.pdf"},
	} {
		if u := caso.h.UltimaProvidencia; u == nil || u.Tipo != "anexo" || u.Quem == "" || u.OQue != caso.ultima {
			t.Errorf("%s: última providência %+v", caso.quem, u)
		}
		feito := strings.Join(oQueFoiFeito(caso.h), "\n")
		if caso.h.Feito.Total != antes+3 || strings.Count(feito, ".pdf") != 3 || !strings.Contains(feito, "anexo: CNIS.pdf") || !strings.Contains(feito, caso.contrato) {
			t.Errorf("%s: total %d, quer %d:\n%s", caso.quem, caso.h.Feito.Total, antes+3, feito)
		}
	}
}
