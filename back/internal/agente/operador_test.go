package agente

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

type conversaDeTeste struct {
	tenant, conversa, contato pgtype.UUID
}

func novaConversa(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) conversaDeTeste {
	t.Helper()
	c := conversaDeTeste{tenant: tenant}
	err := pool.QueryRow(t.Context(), `WITH ct AS (
			INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', gen_random_uuid()::text, $2) RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		SELECT $1, ct.id, 'whatsapp', now() FROM ct RETURNING id, contato_id`, tenant, nome).Scan(&c.conversa, &c.contato)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range [][2]string{{"entrada", "Oi, aqui é a Maria Souza, fui demitida"}, {"saida", "Oi, Maria! Pode me contar?"}} {
		_, err := pool.Exec(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
			VALUES ($1, $2, 'whatsapp', gen_random_uuid()::text, $3, 'text', jsonb_build_object('text', jsonb_build_object('body', $4::text)), 'recebida', now())`,
			tenant, c.conversa, m[0], m[1])
		if err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func ligarOperador(t *testing.T, m *Modulo, tenant pgtype.UUID) {
	t.Helper()
	if _, err := m.Ligar(t.Context(), tenant, PapelOperador, true); err != nil {
		t.Fatal(err)
	}
}

func fechar(t *testing.T, f *Fechador, c conversaDeTeste) error {
	t.Helper()
	return fecharNaTentativa(t, f, c, 1)
}

func fecharNaTentativa(t *testing.T, f *Fechador, c conversaDeTeste, tentativa int) error {
	t.Helper()
	job := &river.Job[FechamentoArgs]{JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: 5},
		Args: FechamentoArgs{TenantID: c.tenant.String(), ConversaID: c.conversa.String()}}
	return f.Work(t.Context(), job)
}

func (c conversaDeTeste) ficha(t *testing.T, pool *pgxpool.Pool) (resumo, compromissos, nome string) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `SELECT cv.resumo, cv.compromissos::text, ct.nome FROM conversas cv
		JOIN contatos ct ON ct.id = cv.contato_id WHERE cv.tenant_id = $1 AND cv.id = $2`, c.tenant, c.conversa).Scan(&resumo, &compromissos, &nome)
	if err != nil {
		t.Fatal(err)
	}
	return resumo, compromissos, nome
}

// Cenário 22: o Operador desligado não chama o modelo nem mexe na ficha.
func TestFechamentoComOperadorDesligado(t *testing.T) {
	a := novoAmbiente(t)
	c := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo()
	if err := fechar(t, NewFechador(a.pool, m, 0), c); err != nil {
		t.Fatal(err)
	}
	if len(m.Pedidos()) != 0 {
		t.Errorf("chamou o modelo %d vezes com o operador desligado", len(m.Pedidos()))
	}
}

// Cenários 21 e 22: sem ferramentas, modelo rápido, uma correção do JSON, resumo e nome gravados.
func TestFechamentoGravaResumoENome(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.m, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo(iateste.Texto("Claro! Segue o resumo."),
		iateste.Texto("```json\n{\"resumo\":\"Maria foi demitida e quer orientação.\",\"compromissos\":[\"Enviar a carteira de trabalho até sexta\",\" \"],\"nomeDoContato\":\"Maria Souza\"}\n```"))
	if err := fechar(t, NewFechador(a.pool, m, 0), c); err != nil {
		t.Fatal(err)
	}
	if len(m.Pedidos()) != 2 {
		t.Fatalf("pedidos = %d, quero 2 (uma correção)", len(m.Pedidos()))
	}
	p := m.Pedidos()[0]
	if p.Modelo != ia.ModeloRapido || len(p.Ferramentas) != 0 {
		t.Errorf("pedido com modelo %q e %d ferramentas; quero o rápido e nenhuma", p.Modelo, len(p.Ferramentas))
	}
	if !strings.Contains(p.Mensagens[0].Texto, "Cliente: Oi, aqui é a Maria Souza") {
		t.Errorf("conversa fora do pedido: %q", p.Mensagens[0].Texto)
	}
	resumo, compromissos, nome := c.ficha(t, a.pool)
	if resumo != "Maria foi demitida e quer orientação." || compromissos != `["Enviar a carteira de trabalho até sexta"]` || nome != "Maria Souza" {
		t.Errorf("ficha = %q %s %q", resumo, compromissos, nome)
	}
}

// Cenários 22 e 23: nome já preenchido não muda; o resumo anterior entra no pedido para acumular.
func TestFechamentoNaoTrocaNomeEAcumulaResumo(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.m, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "Maria (WhatsApp)")
	f := NewFechador(a.pool, iateste.Novo(iateste.Texto(`{"resumo":"Primeiro.","compromissos":[],"nomeDoContato":"Maria Souza"}`)), 0)
	if err := fechar(t, f, c); err != nil {
		t.Fatal(err)
	}
	m := iateste.Novo(iateste.Texto(`{"resumo":"Segundo.","compromissos":[],"nomeDoContato":""}`))
	if err := fechar(t, NewFechador(a.pool, m, 0), c); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Pedidos()[0].Volatil, "Resumo anterior: Primeiro.") {
		t.Errorf("resumo anterior fora do pedido: %q", m.Pedidos()[0].Volatil)
	}
	if resumo, _, nome := c.ficha(t, a.pool); resumo != "Segundo." || nome != "Maria (WhatsApp)" {
		t.Errorf("ficha = %q %q", resumo, nome)
	}
}

func TestFechamentoFalhas(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.m, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "")
	var cancelado *river.JobCancelError
	err := fechar(t, NewFechador(a.pool, iateste.Novo(iateste.Texto("nada"), iateste.Texto("ainda nada")), 0), c)
	if !errors.As(err, &cancelado) {
		t.Errorf("JSON inválido duas vezes = %v, quero cancelar", err)
	}
	for _, e := range []error{ia.ErrChaveRecusada, ia.ErrRecusado} {
		if err := fechar(t, NewFechador(a.pool, iateste.Novo(iateste.Falha(e)), 0), c); !errors.As(err, &cancelado) {
			t.Errorf("%v = %v, quero cancelar", e, err)
		}
	}
	err = fechar(t, NewFechador(a.pool, iateste.Novo(iateste.Falha(ia.ErrIndisponivel)), 0), c)
	if err == nil || errors.As(err, &cancelado) {
		t.Errorf("indisponível = %v, quero repetir", err)
	}
	if resumo, _, _ := c.ficha(t, a.pool); resumo != "" {
		t.Errorf("falha gravou resumo %q", resumo)
	}
}

// Isolamento: o job com o tenant B e a conversa de A não lê nem grava nada.
func TestFechamentoOutroTenant(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.m, a.tenantA)
	ligarOperador(t, a.m, a.tenantB)
	c := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo(iateste.Texto(`{"resumo":"Vazou.","compromissos":[],"nomeDoContato":"X"}`))
	err := fechar(t, NewFechador(a.pool, m, 0), conversaDeTeste{tenant: a.tenantB, conversa: c.conversa})
	var cancelado *river.JobCancelError
	if !errors.As(err, &cancelado) || len(m.Pedidos()) != 0 {
		t.Errorf("outro tenant = %v, %d pedidos", err, len(m.Pedidos()))
	}
	if resumo, _, nome := c.ficha(t, a.pool); resumo != "" || nome != "" {
		t.Errorf("ficha de A mexida: %q %q", resumo, nome)
	}
}

// avisosDoFechamento lista os avisos críticos de falha do agente no escritório, como "ref|título".
func avisosDoFechamento(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) []string {
	t.Helper()
	linhas, err := pool.Query(t.Context(), `SELECT coalesce(ref_id::text, '') || '|' || titulo FROM avisos
		WHERE tenant_id = $1 AND tipo = 'agente_falhou' AND gravidade = 'critico' ORDER BY titulo`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	v, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Spec 051, cenário 1: o erro que não adianta repetir cancela o job e abre aviso crítico; a chave é do escritório.
func TestFechamentoCanceladoAbreAviso(t *testing.T) {
	casos := []struct {
		nome       string
		modelo     *iateste.Falso
		titulo     string
		daConversa bool
	}{
		{"chave recusada", iateste.Novo(iateste.Falha(ia.ErrChaveRecusada)), aviso.TituloChaveIARecusada, false},
		{"conteúdo recusado", iateste.Novo(iateste.Falha(ia.ErrRecusado)), "Resumo da conversa não foi gerado", true},
		{"JSON inválido", iateste.Novo(iateste.Texto("nada"), iateste.Texto("ainda nada")), "Resumo da conversa não foi gerado", true},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			a := novoAmbiente(t)
			ligarOperador(t, a.m, a.tenantA)
			c := novaConversa(t, a.pool, a.tenantA, "")
			var cancelado *river.JobCancelError
			if err := fechar(t, NewFechador(a.pool, tc.modelo, 0), c); !errors.As(err, &cancelado) {
				t.Fatalf("err = %v, quero cancelar", err)
			}
			ref := ""
			if tc.daConversa {
				ref = c.conversa.String()
			}
			if got := avisosDoFechamento(t, a.pool, a.tenantA); !slices.Equal(got, []string{ref + "|" + tc.titulo}) {
				t.Errorf("avisos = %q", got)
			}
			if got := avisosDoFechamento(t, a.pool, a.tenantB); len(got) != 0 {
				t.Errorf("aviso vazou para o outro escritório: %q", got)
			}
		})
	}
}

// Spec 051, cenário 2: erro passageiro repete calado; na 5ª tentativa abre "o fechamento não terminou".
func TestFechamentoUltimaTentativaAbreAviso(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.m, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "")
	var cancelado *river.JobCancelError
	for tentativa := 1; tentativa <= 4; tentativa++ {
		err := fecharNaTentativa(t, NewFechador(a.pool, iateste.Novo(iateste.Falha(ia.ErrIndisponivel)), 0), c, tentativa)
		if err == nil || errors.As(err, &cancelado) {
			t.Fatalf("tentativa %d = %v, quero repetir", tentativa, err)
		}
	}
	if got := avisosDoFechamento(t, a.pool, a.tenantA); len(got) != 0 {
		t.Fatalf("aviso antes da última tentativa: %q", got)
	}
	err := fecharNaTentativa(t, NewFechador(a.pool, iateste.Novo(iateste.Falha(ia.ErrIndisponivel)), 0), c, 5)
	if err == nil || errors.As(err, &cancelado) {
		t.Errorf("última tentativa = %v, quero o erro devolvido", err)
	}
	want := []string{c.conversa.String() + "|O fechamento da conversa não terminou"}
	if got := avisosDoFechamento(t, a.pool, a.tenantA); !slices.Equal(got, want) {
		t.Errorf("avisos = %q, quero %q", got, want)
	}
}
