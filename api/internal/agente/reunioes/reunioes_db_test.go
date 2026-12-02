package reunioes

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agenda/google"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 063 contra o Postgres, com o Google falso: a leitura fica no tenant, a proposta não grava, o aceite grava.

// googleFalso é o Google e a agenda ao mesmo tempo, sempre livre.
type googleFalso struct{ criados, apagados int }

func (g *googleFalso) URLAutorizacao(string) string                              { return "" }
func (g *googleFalso) Trocar(context.Context, string) ([]byte, error)            { return nil, nil }
func (g *googleFalso) Agenda(context.Context, []byte) (agenda.Calendario, error) { return g, nil }
func (g *googleFalso) Calendarios(context.Context) ([]google.Calendario, error)  { return nil, nil }
func (g *googleFalso) Livres(context.Context, string, time.Time, time.Time) ([]google.Bloco, error) {
	return nil, nil
}
func (g *googleFalso) CriarEvento(_ context.Context, _, chave string, e google.NovoEvento) (google.Evento, error) {
	g.criados++
	return google.Evento{ID: google.IDEvento(chave), Inicio: e.Inicio, Fim: e.Fim}, nil
}
func (g *googleFalso) Evento(context.Context, string, string) (google.Evento, error) {
	return google.Evento{}, nil
}
func (g *googleFalso) ApagarEvento(context.Context, string, string) error { g.apagados++; return nil }

type cena struct {
	pool *pgxpool.Pool
	g    *googleFalso
	ag   *agenda.Modulo
	c    *cifra.Cifra
}

func novaCena(t *testing.T) cena {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString([]byte("chave-de-teste-com-32-bytes-ok!!")))
	if err != nil {
		t.Fatal(err)
	}
	g := &googleFalso{}
	ag, err := agenda.New(pool, c, g, []byte("chave-do-state"))
	if err != nil {
		t.Fatal(err)
	}
	return cena{pool: pool, g: g, ag: ag, c: c}
}

type escritorio struct{ tenant, usuario, conversa pgtype.UUID }

// escritorio cria tenant, admin, a agenda conectada e uma conversa por cliente dado; devolve a última conversa.
func (c cena) escritorio(t *testing.T, clientes ...string) escritorio {
	t.Helper()
	var e escritorio
	err := c.pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, 'admin-' || uuidv7() || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING tenant_id, id`).Scan(&e.tenant, &e.usuario)
	if err != nil {
		t.Fatal(err)
	}
	token, err := c.c.Cifrar([]byte(`{"t":1}`), e.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	c.exec(t, `INSERT INTO agendas_google (tenant_id, token_cifrado, status, conectada_por) VALUES ($1, $2, 'conectada', $3)`,
		e.tenant, token, e.usuario)
	for _, nome := range clientes {
		err = c.pool.QueryRow(t.Context(), `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING tenant_id, id)
			INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
			SELECT tenant_id, id, 'whatsapp', now() FROM ct RETURNING id`, e.tenant, nome).Scan(&e.conversa)
		if err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (c cena) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := c.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (c cena) contar(t *testing.T, tenant pgtype.UUID, status string) int {
	t.Helper()
	var n int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM reunioes WHERE tenant_id = $1 AND status = $2`, tenant, status).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// perguntar roda o agente com uma chamada de ferramenta e devolve a resposta e o que a ferramenta deu ao modelo.
func (c cena) perguntar(t *testing.T, quem sessao.Identidade, nome, entrada string) (equipe.Resposta, ia.Resultado) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
	r, err := New(c.ag, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return r, ms[len(ms)-1].Resultados[0]
}

func identidade(e escritorio, p sessao.Papel) sessao.Identidade {
	return sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: p}
}

// proximaSegunda14h é um horário de atendimento pelo menos uma semana à frente.
func proximaSegunda14h() time.Time {
	d := time.Now().In(fusoSP).AddDate(0, 0, 7)
	for d.Weekday() != time.Monday {
		d = d.AddDate(0, 0, 1)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 14, 0, 0, 0, fusoSP)
}

func TestLeitura_SoDoTenantDeQuemPergunta(t *testing.T) {
	c := novaCena(t)
	a, b := c.escritorio(t, "Maria Silva"), c.escritorio(t, "Maria Souza")
	amanha := time.Now().Add(24 * time.Hour)
	for _, e := range []escritorio{a, b} {
		c.exec(t, `INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
			VALUES ($1, $2, 'ev', $3, $4, 'ia', uuidv7())`, e.tenant, e.conversa, amanha, amanha.Add(time.Hour))
	}
	hoje := time.Now().In(fusoSP).Format(time.DateOnly)
	ate := amanha.AddDate(0, 0, 1).In(fusoSP).Format(time.DateOnly)
	r, res := c.perguntar(t, identidade(a, sessao.Atendente), ListarReunioesDoPeriodo.Nome, `{"de":"`+hoje+`","ate":"`+ate+`"}`)
	if res.Erro || !strings.Contains(res.Conteudo, "Maria Silva") || strings.Contains(res.Conteudo, "Souza") ||
		!strings.Contains(res.Conteudo, "/caixa?aba=todas\\u0026conversa="+a.conversa.String()) || r.Acao != nil {
		t.Errorf("listar = %+v, %s", r, res.Conteudo)
	}
}

func TestMarcar_PropostaNaoGrava_AceiteGrava(t *testing.T) {
	c := novaCena(t)
	a := c.escritorio(t, "João Pereira")
	quem := identidade(a, sessao.Atendente)
	inicio := proximaSegunda14h()
	r, res := c.perguntar(t, quem, ProporMarcarReuniao.Nome, `{"cliente":"joão","inicio":"`+inicio.Format("2006-01-02T15:04")+`"}`)
	if res.Erro || r.Acao == nil || r.Acao.Tipo != TipoMarcar || !strings.Contains(r.Acao.Resumo, "João Pereira") ||
		c.contar(t, a.tenant, "marcada") != 0 || c.g.criados != 0 {
		t.Fatalf("proposta = %+v, %+v", r.Acao, res)
	}
	msg, err := New(c.ag, nil).ExecutarAcao(t.Context(), quem, *r.Acao)
	if err != nil || !strings.Contains(msg, "marcada") || c.contar(t, a.tenant, "marcada") != 1 || c.g.criados != 1 {
		t.Fatalf("executar = %q, %v", msg, err)
	}
}

func TestDesmarcar_PropostaNaoGrava_AceiteGrava(t *testing.T) {
	c := novaCena(t)
	a := c.escritorio(t, "João Pereira")
	quem := identidade(a, sessao.Atendente)
	inicio := proximaSegunda14h()
	c.exec(t, `INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
		VALUES ($1, $2, 'ev', $3, $4, 'ia', uuidv7())`, a.tenant, a.conversa, inicio, inicio.Add(time.Hour))
	r, res := c.perguntar(t, quem, ProporDesmarcarReuniao.Nome, `{"cliente":"Pereira"}`)
	if res.Erro || r.Acao == nil || r.Acao.Tipo != TipoDesmarcar || c.contar(t, a.tenant, "desmarcada") != 0 {
		t.Fatalf("proposta de desmarcar = %+v, %+v", r.Acao, res)
	}
	if _, err := New(c.ag, nil).ExecutarAcao(t.Context(), quem, *r.Acao); err != nil || c.contar(t, a.tenant, "desmarcada") != 1 || c.g.apagados != 1 {
		t.Fatalf("desmarcar = %v", err)
	}
}

// Outro tenant aceitando o cartão não acha a conversa: nada grava.
func TestExecutar_OutroTenantNaoGrava(t *testing.T) {
	c := novaCena(t)
	a, b := c.escritorio(t, "João Pereira"), c.escritorio(t)
	r, _ := c.perguntar(t, identidade(a, sessao.Atendente), ProporMarcarReuniao.Nome,
		`{"cliente":"João","inicio":"`+proximaSegunda14h().Format("2006-01-02T15:04")+`"}`)
	if r.Acao == nil {
		t.Fatal("sem proposta")
	}
	_, err := New(c.ag, nil).ExecutarAcao(t.Context(), identidade(b, sessao.Admin), *r.Acao)
	if !errors.Is(err, agenda.ErrNaoEncontrada) || c.contar(t, a.tenant, "marcada")+c.contar(t, b.tenant, "marcada") != 0 {
		t.Errorf("outro tenant: %v", err)
	}
}

func TestSemPermissao_NemCartaoNemExecucao(t *testing.T) {
	c := novaCena(t)
	a := c.escritorio(t, "João Pereira")
	quem := identidade(a, "")
	r, res := c.perguntar(t, quem, ProporMarcarReuniao.Nome, `{"cliente":"João","inicio":"`+proximaSegunda14h().Format("2006-01-02T15:04")+`"}`)
	if !res.Erro || res.Conteudo != semAcesso || r.Acao != nil {
		t.Fatalf("sem papel = %+v, %+v", r.Acao, res)
	}
	dados, _ := json.Marshal(dadosMarcar{ConversaID: a.conversa, Inicio: proximaSegunda14h(), Chave: a.usuario})
	_, err := New(c.ag, nil).ExecutarAcao(t.Context(), quem, equipe.Acao{Tipo: TipoMarcar, Dados: dados})
	if !errors.Is(err, ErrSemPermissao) || c.contar(t, a.tenant, "marcada") != 0 {
		t.Errorf("executar sem papel = %v", err)
	}
}

func TestMarcar_DoisClientesComONomeRecusa(t *testing.T) {
	c := novaCena(t)
	a := c.escritorio(t, "Maria Silva", "Maria Souza")
	r, res := c.perguntar(t, identidade(a, sessao.Atendente), ProporMarcarReuniao.Nome,
		`{"cliente":"Maria","inicio":"`+proximaSegunda14h().Format("2006-01-02T15:04")+`"}`)
	if !res.Erro || r.Acao != nil || !strings.Contains(res.Conteudo, "Maria Silva") || !strings.Contains(res.Conteudo, "Maria Souza") {
		t.Errorf("homônimos = %+v, %+v", r.Acao, res)
	}
	if _, err := New(c.ag, nil).ExecutarAcao(t.Context(), identidade(a, sessao.Admin), equipe.Acao{Tipo: "agenda.outra"}); err == nil {
		t.Error("tipo desconhecido executou")
	}
}
