package minutas

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Item 15 na análise em lote: a Análise sigilosa só mostra os valores a quem a criou e ao admin (a regra do
// GET /v1/minutas/{id}); para o colega, a linha e a planilha saem vazias com o motivo "análise sigilosa".
func TestLoteAnaliseSigilosaEscondeValores(t *testing.T) {
	e := novoAmbiente(t)
	outro := novoContato(t, e, e.a.tenant)
	e.docDe(t, e.a.tenant, e.a.contato, e.a.usuario, "Contrato")
	e.docDe(t, e.a.tenant, outro, e.a.usuario, "Contrato")
	l := e.lote(t, "POST", "/v1/lotes", corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a08", []pgtype.UUID{e.a.contato, outro}, nil), http.StatusAccepted)
	e.exec(t, `UPDATE minutas SET estado = 'pronta', sigilosa = true, valores_colunas = '{"Risco": "Alto", "Prazo": "15 dias"}'
		WHERE id = $1`, l.Linhas[0].MinutaID)
	var colega pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'c', 'atendente', 'h') RETURNING id`, e.a.tenant).Scan(&colega); err != nil {
		t.Fatal(err)
	}
	var lote pgtype.UUID
	_ = lote.Scan(l.ID)

	dono := e.lote(t, "GET", "/v1/lotes/"+l.ID, "", http.StatusOK)
	if dono.Linhas[0].Valores["Risco"] != "Alto" || dono.Linhas[0].Motivo != "" {
		t.Errorf("quem criou não viu os valores: %+v", dono.Linhas[0])
	}
	admin, err := e.m.VerLote(t.Context(), Quem{TenantID: e.a.tenant, UsuarioID: colega, Admin: true}, lote)
	if err != nil || admin.Linhas[0].Valores["Risco"] != "Alto" {
		t.Errorf("admin = %+v %v", admin.Linhas, err)
	}

	alheio := Quem{TenantID: e.a.tenant, UsuarioID: colega}
	visto, err := e.m.VerLote(t.Context(), alheio, lote)
	if err != nil {
		t.Fatal(err)
	}
	if li := visto.Linhas[0]; li.Valores["Risco"] != "" || li.Valores["Prazo"] != "" || len(li.Valores) != 2 || li.Motivo != motivoSigilosa {
		t.Errorf("colega viu a sigilosa: %+v", li)
	}
	csv, err := e.m.ExportarPlanilhaLote(t.Context(), alheio, lote)
	if err != nil {
		t.Fatal(err)
	}
	if s := string(csv); strings.Contains(s, "Alto") || strings.Contains(s, "15 dias") || !strings.Contains(s, ";;;Pronta: análise sigilosa\r\n") {
		t.Errorf("planilha do colega = %q", s)
	}
}
