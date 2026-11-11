package bi

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil"
)

// Spec 039-C (item 5): funil da semana pela rota, com a semana anterior, semana vazia e o escritório B no mesmo banco.

// lead põe o contato da conversa na etapa dada desde o instante dado.
func (m *mesa) lead(t *testing.T, token string, conv pgtype.UUID, chave, desde string) {
	t.Helper()
	tenant := m.tenant[token]
	if _, err := m.pool.Exec(t.Context(), `SELECT semear_etapas_funil($1)`, tenant); err != nil {
		t.Fatal(err)
	}
	m.inserir(t, `INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
		SELECT $1, c.contato_id, 'lead', e.id, $4 FROM conversas c JOIN etapas_funil e ON e.tenant_id = c.tenant_id
		WHERE c.tenant_id = $1 AND c.id = $2 AND e.chave = $3 RETURNING id`, tenant, conv, chave, quando(desde))
}

func (m *mesa) funilDaSemana(t *testing.T, inicio string) funil.Resumo {
	t.Helper()
	var rel struct{ Funil *funil.Resumo }
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio="+inicio, "", &rel); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	if rel.Funil == nil {
		t.Fatal("funil = null, quero o bloco (039-C)")
	}
	return *rel.Funil
}

func TestFunilDaSemana_FecharamAndamentoParadosComTenant(t *testing.T) {
	m := novaMesa(t)
	m.lead(t, "a", m.conversa(t, "a", "Ana", "2026-10-01 09:00"), "fechamento", "2026-10-28 10:00")
	m.lead(t, "a", m.conversa(t, "a", "Bia", "2026-10-01 09:00"), "fechamento", "2026-11-01 21:30")  // domingo à noite
	m.lead(t, "a", m.conversa(t, "a", "Caio", "2026-10-01 09:00"), "fechamento", "2026-10-20 10:00") // semana anterior
	m.lead(t, "a", m.conversa(t, "a", "Duda", "2026-10-01 09:00"), "fechamento", "2026-11-02 00:00") // semana seguinte
	m.lead(t, "a", m.conversa(t, "a", "Edu", "2026-10-01 09:00"), "lead_novo", "2026-10-10 10:00")
	m.lead(t, "a", m.conversa(t, "a", "Fábio", "2026-10-01 09:00"), "qualificacao", "2026-10-27 10:00")
	m.lead(t, "b", m.conversa(t, "b", "Gil", "2026-10-01 09:00"), "fechamento", "2026-10-28 10:00")
	m.lead(t, "b", m.conversa(t, "b", "Hugo", "2026-10-01 09:00"), "lead_novo", "2026-10-28 10:00")

	quero := funil.Resumo{Fecharam: 2, FecharamAntes: 1, EmAndamento: 2, ParadosNoTopo: 1}
	if got := m.funilDaSemana(t, "2026-10-26"); got != quero {
		t.Errorf("funil = %+v, quero %+v", got, quero)
	}
}

func TestFunilDaSemana_VaziaVemZerada(t *testing.T) {
	m := novaMesa(t)
	m.lead(t, "b", m.conversa(t, "b", "Gil", "2026-10-01 09:00"), "fechamento", "2026-10-28 10:00")
	if got := m.funilDaSemana(t, "2026-10-26"); got != (funil.Resumo{}) {
		t.Errorf("funil = %+v, quero tudo zero", got)
	}
}
