package funil

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// destino grava um destino de webhook do escritório que assina contato.etapa_mudou.
func (m mesa) destino(t *testing.T, token string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
		VALUES ($1, 'Planilha', 'https://hooks.exemplo.com/nm', ARRAY['contato.etapa_mudou'], '\x00') RETURNING id`, m.tenant[token])
}

func (m mesa) entregas(t *testing.T, destino pgtype.UUID) (n int, corpo map[string]any) {
	t.Helper()
	err := m.pool.QueryRow(t.Context(), `SELECT count(*), coalesce(max(corpo::text), '{}')::jsonb FROM entregas_webhook WHERE destino_id = $1`,
		destino).Scan(&n, &corpo)
	if err != nil {
		t.Fatal(err)
	}
	return n, corpo
}

// Item 31: a troca de etapa chega ao destino do escritório que moveu, só com ids, e nunca ao do outro.
func TestFunil_WebhookDeSaida(t *testing.T) {
	m := novaMesa(t)
	dA, dB := m.destino(t, "a"), m.destino(t, "b")
	lead := m.lead(t, "a", "Maria", "5511999990001", "lead_novo")
	corpo := `{"de":"` + m.etapa(t, "a", "lead_novo") + `","para":"` + m.etapa(t, "a", "qualificacao") + `"}`
	if st, d := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+lead+"/etapa-funil", corpo); st != http.StatusOK {
		t.Fatalf("mover = %d %v", st, d)
	}
	n, c := m.entregas(t, dA)
	dados, _ := c["dados"].(map[string]any)
	if n != 1 || c["evento"] != "contato.etapa_mudou" || dados["contatoId"] != lead || dados["nome"] != nil {
		t.Errorf("entrega do A = %d %v", n, c)
	}
	if n, _ := m.entregas(t, dB); n != 0 {
		t.Errorf("destino do B recebeu %d entregas", n)
	}
}

// Item 4: contato com processo vinculado é cliente e fica fora do quadro.
func TestFunil_ProcessoVinculadoForaDoQuadro(t *testing.T) {
	m := novaMesa(t)
	lead := m.lead(t, "a", "Ana Processo", "5511999990005", "lead_novo")
	m.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por)
		VALUES ($1, '00000011220268260001', $2, 'equipe') RETURNING id`, m.tenant["a"], lead)
	if c := m.colunas(t, "a", ""); c["lead_novo"][0].(float64) != 0 || len(c["lead_novo"][1].([]string)) != 0 {
		t.Errorf("contato com processo no quadro: %v", c["lead_novo"])
	}
}
