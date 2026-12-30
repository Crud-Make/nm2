package financas

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type parcela struct {
	centavos        int64
	vence, situacao string
}

// honorario cria o contato, a pasta ligada a ele e um honorário com as parcelas.
func honorario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, contato, pasta, forma, situacao string, ps ...parcela) {
	t.Helper()
	total := int64(0)
	for _, p := range ps {
		total += p.centavos
	}
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id),
		cl AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, $3) RETURNING id),
		l AS (INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) SELECT $1, cl.id, c.id FROM c, cl)
		INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma, situacao, observacao, criado_em)
		SELECT $1, id, 'Ação previdenciária', greatest($4, 1), $5, $6, 'OBS-INTERNA', clock_timestamp() FROM c RETURNING id`,
		tenant, contato, pasta, total, forma, situacao).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range ps {
		// 23h30 em São Paulo já é o dia seguinte em UTC: a data da baixa tem de ser a de São Paulo.
		if _, err := pool.Exec(t.Context(), `INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
			VALUES ($1, $2, $3, $4, $5::text::date, $6, CASE WHEN $6 = 'paga' THEN ($5 || ' 23:30-03')::timestamptz END)`,
			tenant, id, i+1, p.centavos, p.vence, p.situacao); err != nil {
			t.Fatal(err)
		}
	}
}

// consultar roda a ferramenta em 29/12/2026 e devolve o que o modelo leu.
func consultar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, entrada string) string {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: "consultar_honorarios", Entrada: json.RawMessage(entrada)}), iateste.Texto("ok"))
	agora := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	if _, err := New(pool, nil, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: agora}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	res := ms[len(ms)-1].Resultados[0]
	if res.Erro {
		t.Fatalf("%s = %q", entrada, res.Conteudo)
	}
	return iateste.Dentro(res.Conteudo)
}

// Spec 114, item 13: "o Osvaldo tá devendo?" lê os honorários dele, com as somas prontas e sem telefone, observação nem id.
func TestConsultarHonorarios_SomasProntas(t *testing.T) {
	pool := testebanco.Pool(t)
	quem, _ := escritorio(t, pool)
	honorario(t, pool, quem.TenantID, "Osvaldo", "Osvaldo de Souza Lacerda", "parcelado", "ativo",
		parcela{50000, "2026-10-10", "paga"}, parcela{60000, "2026-11-10", "aberta"}, parcela{10000, "2026-12-28", "aberta"},
		parcela{54000, "2026-12-29", "aberta"}, parcela{5000, "2027-02-10", "cancelada"})
	quero := `{"onde":"honorários lançados no Financeiro, pelo nome do contato, pelo da pasta do cliente ou pela descrição",` +
		`"total":1,"temMais":false,"honorarios":[{"cliente":"Osvaldo de Souza Lacerda","descricao":"Ação previdenciária","forma":"parcelado","situacao":"ativo",` +
		`"valorTotal":"R$ 1.790,00","vencidoEmAberto":"R$ 700,00","aVencer":"R$ 540,00","faltaPagar":"R$ 1.240,00","pago":"R$ 500,00","parcelas":[` +
		`{"parcela":"1 de 5","valor":"R$ 500,00","vencimento":"10/10/2026","situacao":"paga em 10/10/2026"},` +
		`{"parcela":"2 de 5","valor":"R$ 600,00","vencimento":"10/11/2026","situacao":"venceu em 10/11 e segue em aberto"},` +
		`{"parcela":"3 de 5","valor":"R$ 100,00","vencimento":"28/12/2026","situacao":"venceu em 28/12 e segue em aberto"},` +
		`{"parcela":"4 de 5","valor":"R$ 540,00","vencimento":"29/12/2026","situacao":"vence hoje"},` +
		`{"parcela":"5 de 5","valor":"R$ 50,00","vencimento":"10/02/2027","situacao":"cancelada"}]}]}`
	if veio := consultar(t, pool, quem, `{"cliente":"Osvaldo Lacerda"}`); veio != quero {
		t.Errorf("veio  %s\nquero %s", veio, quero)
	}
	honorario(t, pool, quem.TenantID, "Osvaldo", "Osvaldo de Souza Lacerda", "avista", "ativo", parcela{100000, "2027-01-10", "aberta"})
	soma := `"somaDeTodos":{"vencidoEmAberto":"R$ 700,00","aVencer":"R$ 1.540,00","faltaPagar":"R$ 2.240,00","pago":"R$ 500,00"}`
	if veio := consultar(t, pool, quem, `{"cliente":"Osvaldo Lacerda"}`); !strings.Contains(veio, soma) {
		t.Errorf("dois honorários = %s, quero %s", veio, soma)
	}
}

// Só atrasados não traz quem está em dia nem o cancelado; o nome casa sem acento, em parte e pela pasta; nada do outro escritório.
func TestConsultarHonorarios_Filtros(t *testing.T) {
	pool := testebanco.Pool(t)
	quem, _ := escritorio(t, pool)
	outro, _ := escritorio(t, pool)
	vencida, emDia := parcela{100, "2026-12-10", "aberta"}, parcela{100, "2027-01-10", "aberta"}
	honorario(t, pool, outro.TenantID, "Osvaldo", "Osvaldo de Souza Lacerda", "avista", "ativo", vencida)
	honorario(t, pool, quem.TenantID, "Osvaldo", "Osvaldo de Souza Lacerda", "avista", "ativo", vencida)
	honorario(t, pool, quem.TenantID, "Zé da Obra", "José Antônio Conceição", "parcelado", "ativo", vencida, emDia)
	honorario(t, pool, quem.TenantID, "Marta", "Marta Prado", "avista", "ativo", emDia)
	honorario(t, pool, quem.TenantID, "Caio", "Caio Reis", "avista", "cancelado", vencida)
	honorario(t, pool, quem.TenantID, "Eva", "Eva Lins", "exito", "ativo")
	for entrada, quero := range map[string][]string{
		`{}`:                                     {"Eva Lins", "Caio Reis", "Marta Prado", "José Antônio Conceição", "Osvaldo de Souza Lacerda"},
		`{"soAtrasados":true}`:                   {"José Antônio Conceição", "Osvaldo de Souza Lacerda"},
		`{"cliente":"lacerda osvaldo"}`:          {"Osvaldo de Souza Lacerda"},
		`{"cliente":"JOSE da conceicao"}`:        {"José Antônio Conceição"},
		`{"cliente":"ze da obra"}`:               {"José Antônio Conceição"},
		`{"cliente":"osvaldo lima"}`:             {},
		`{"cliente":"marta","soAtrasados":true}`: {},
	} {
		veio := consultar(t, pool, quem, entrada)
		var r struct {
			Honorarios []struct{ Cliente string }
			Total      int
			Onde       string
		}
		if err := json.Unmarshal([]byte(veio), &r); err != nil {
			t.Fatal(err)
		}
		nomes := []string{}
		for _, h := range r.Honorarios {
			nomes = append(nomes, h.Cliente)
		}
		if !slices.Equal(nomes, quero) || r.Total != len(quero) || r.Onde == "" || !strings.Contains(veio, `"honorarios":[`) {
			t.Errorf("%s: %s, quero %v", entrada, veio, quero)
		}
	}
	if veio := consultar(t, pool, quem, `{"cliente":"eva"}`); !strings.Contains(veio, "honorário de êxito não tem parcela") {
		t.Errorf("êxito = %s", veio)
	}
}

// A página corta em 50: o total segue exato e temMais avisa.
func TestConsultarHonorarios_DizQuandoCortou(t *testing.T) {
	pool := testebanco.Pool(t)
	quem, _ := escritorio(t, pool)
	honorario(t, pool, quem.TenantID, "Marta", "Marta Prado", "exito", "ativo")
	if _, err := pool.Exec(t.Context(), `INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma)
		SELECT tenant_id, contato_id, descricao, 1, forma FROM honorarios, generate_series(1, 50) WHERE tenant_id = $1`, quem.TenantID); err != nil {
		t.Fatal(err)
	}
	if veio := consultar(t, pool, quem, `{}`); !strings.Contains(veio, `"total":51,"temMais":true,"honorarios":[`) || strings.Count(veio, `"cliente"`) != 50 {
		t.Errorf("cortada = %.200s", veio)
	}
}
