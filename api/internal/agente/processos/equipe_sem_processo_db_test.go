package processos

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 117: a audiência fica na pasta, e o cliente sem processo ligado não some da busca de processo; o de outro escritório, sim. A parte
// contrária é achada sem acento.
func TestEquipe_ClienteSemProcesso(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	comCliente(t, pool, a, a.processo, "Marta Teles", "", "Construção Açaí")
	audiencia := func(e escritorio, nome, local string) {
		var id pgtype.UUID
		scan(t, pool, `INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, $2, $3) RETURNING id`, []any{e.tenant, nome, e.usuario}, &id)
		scan(t, pool, `INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, local, status, advogado_id, criado_por)
			VALUES ($1, $2, 'conciliacao', now() + interval '12 days', $3, 'agendada', $4, $4) RETURNING id`, []any{e.tenant, id, local, e.usuario}, &id)
	}
	audiencia(a, "Quitéria Umbuzeiro Lins", "Fórum A, sala 2")
	audiencia(b, "Quitéria Umbuzeiro Lins", "Fórum B")
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	for nome, entrada := range map[string]string{BuscarProcessos.Nome: `{"busca":"quiteria umbuzeiro"}`, VerProcessoDaEquipe.Nome: `{"processo":"quiteria umbuzeiro"}`} {
		_, res := perguntarEquipe(t, pool, quem, nome, entrada)
		if c := res.Conteudo; res.Erro || !strings.HasPrefix(c, "<conteudo") || !strings.Contains(c, "Fórum A, sala 2") || !strings.Contains(c, `"tipo":"Conciliação"`) ||
			strings.Contains(c, "Fórum B") {
			t.Errorf("%s = %+v", nome, res)
		}
	}
	if _, res := perguntarEquipe(t, pool, quem, BuscarProcessos.Nome, `{"busca":"construcao acai"}`); !strings.Contains(res.Conteudo, a.processo.String()) {
		t.Errorf("parte contrária sem acento = %+v", res)
	}
	if _, res := perguntarEquipe(t, pool, quem, BuscarProcessos.Nome, `{"busca":"Zulmira"}`); !strings.Contains(res.Conteudo, "não afirme que não há processo") {
		t.Errorf("quem não existe = %+v", res)
	}
}
