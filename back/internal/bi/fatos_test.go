package bi

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 039-B: job le-conversas com provedor falso; idempotência, teto, sem chave, tarja e tenant.

func (m *mesa) entrada(t *testing.T, token string, conv pgtype.UUID, texto, em string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em, autor)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'entrada', 'text', jsonb_build_object('text', jsonb_build_object('body', $3::text)),
		'recebida', now() - $4::interval, 'cliente') RETURNING id`, m.tenant[token], conv, texto, em)
}

func (m *mesa) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (m *mesa) tenants() []pgtype.UUID { return []pgtype.UUID{m.tenant["a"], m.tenant["b"]} }

func (m *mesa) rodar(t *testing.T) {
	t.Helper()
	if err := NewLeitorDeConversas(m.mod).Work(t.Context(), nil); err != nil {
		t.Fatalf("Work: %v", err)
	}
}

func TestLeConversas_GravaFatoUmaVezETarja(t *testing.T) {
	m := novaMesa(t)
	c := m.conversa(t, "a", "Joana Pereira", "2026-10-27 09:00")
	m.entrada(t, "a", c, "Joana aqui, CPF 123.456.789-09, e o meu processo?", "1 hour")
	m.entrada(t, "a", c, "bom dia", "50 minutes")
	m.modelo.texto = `{"fatos":[{"n":0,"tipo":"duvida_andamento","resumo":"Perguntou do processo","confianca":"alta"},` +
		`{"n":0,"tipo":"inventado","resumo":"x"},{"n":9,"tipo":"reclamacao","resumo":"x"}]}`
	m.rodar(t)
	m.rodar(t) // segunda rodada: nada novo, nada relido
	if n := len(m.modelo.pedidos); n != 1 {
		t.Fatalf("pedidos ao provedor = %d, quero 1", n)
	}
	enviado := fmt.Sprint(m.modelo.pedidos[0].Mensagens)
	for _, proibido := range []string{"Joana", "Pereira", "123.456.789-09"} {
		if strings.Contains(enviado, proibido) {
			t.Errorf("o provedor recebeu %q: %s", proibido, enviado)
		}
	}
	if n := m.contar(t, `SELECT count(*) FROM fatos_conversa WHERE tenant_id = ANY($1)`, m.tenants()); n != 1 {
		t.Errorf("fatos = %d, quero 1 (tipo inventado e n fora do lote descartados)", n)
	}
	if n := m.contar(t, `SELECT count(*) FROM bi_mensagens_lidas WHERE tenant_id = ANY($1)`, m.tenants()); n != 2 {
		t.Errorf("lidas = %d, quero 2 (mensagem sem fato também foi lida)", n)
	}
}

func TestLeConversas_SemChaveForaDoArETeto(t *testing.T) {
	for nome, prep := range map[string]func(*mesa){
		"sem chave":  func(m *mesa) { m.modelo.err = fmt.Errorf("x: %w", ia.ErrChaveRecusada) },
		"fora do ar": func(m *mesa) { m.modelo.err = ia.ErrIndisponivel },
		"teto":       func(m *mesa) { m.estouro = true },
	} {
		t.Run(nome, func(t *testing.T) {
			m := novaMesa(t)
			prep(m)
			m.entrada(t, "a", m.conversa(t, "a", "Ana", "2026-10-27 09:00"), "oi", "1 hour")
			m.rodar(t) // não devolve erro: o River não repete em laço
			if n := m.contar(t, `SELECT count(*) FROM bi_mensagens_lidas WHERE tenant_id = ANY($1)`, m.tenants()); n != 0 {
				t.Errorf("lidas = %d, quero 0: a próxima rodada tenta de novo", n)
			}
		})
	}
}

func TestFatosNoRelatorio_TenantEResolucao(t *testing.T) {
	m := novaMesa(t)
	ca := m.conversa(t, "a", "Ana", "2026-10-01 09:00")
	cb := m.conversa(t, "b", "Bruno", "2026-10-01 09:00")
	m.entrada(t, "a", ca, "que demora", "1 hour")
	m.entrada(t, "b", cb, "que demora", "1 hour")
	m.modelo.texto = `{"fatos":[{"n":0,"tipo":"reclamacao","resumo":"Reclamou da demora"}]}`
	m.rodar(t)
	var rel Relatorio
	atual := "/v1/bi/semana?inicio=" + semanaDoInstante(time.Now()).Data()
	if st := m.pedir(t, "a", http.MethodGet, atual, "", &rel); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	if rel.FatosTotal != 1 || len(rel.Atencao.Reclamaram) != 1 || rel.Atencao.Reclamaram[0].Nome != "Ana" {
		t.Fatalf("relatório A = total %d, reclamaram %+v; quero só a Ana", rel.FatosTotal, rel.Atencao.Reclamaram)
	}
	m.mensagem(t, "a", ca, "humano", "2099-01-01 00:00") // a saída depois resolve a reclamação
	m.rodar(t)
	if n := m.contar(t, `SELECT count(*) FROM fatos_conversa WHERE situacao = 'novo' AND tenant_id = ANY($1)`, m.tenants()); n != 1 {
		t.Errorf("fatos novos = %d, quero 1 (só a do escritório B segue aberta)", n)
	}
}

func TestLeConversas_TetoDeUmNaoTravaOutro(t *testing.T) {
	m := novaMesa(t)
	m.estourado[m.tenant["a"]] = true
	ca := m.conversa(t, "a", "Ana", "2026-10-01 09:00")
	if _, err := m.pool.Exec(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em, autor)
		SELECT $1, $2, 'whatsapp', uuidv7()::text, 'entrada', 'text', '{"text":{"body":"oi"}}', 'recebida',
		       now() - interval '2 days' + g * interval '1 second', 'cliente'
		FROM generate_series(1, 300) g`, m.tenant["a"], ca); err != nil {
		t.Fatal(err)
	}
	m.entrada(t, "b", m.conversa(t, "b", "Bruno", "2026-10-01 09:00"), "oi", "1 hour")
	m.modelo.texto = `{"fatos":[]}`
	m.rodar(t)
	if n := m.contar(t, `SELECT count(*) FROM bi_mensagens_lidas WHERE tenant_id = $1`, m.tenant["b"]); n != 1 {
		t.Errorf("lidas do escritório B = %d, quero 1: o teto de A não pode travar B", n)
	}
	if n := m.contar(t, `SELECT count(*) FROM bi_mensagens_lidas WHERE tenant_id = $1`, m.tenant["a"]); n != 0 {
		t.Errorf("lidas do escritório A = %d, quero 0 (teto estourado)", n)
	}
}
