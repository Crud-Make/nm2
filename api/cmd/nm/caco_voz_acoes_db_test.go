package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// A tarefa pedida por voz só com a data vence naquele dia em Brasília, como a do chat (spec 084).
func TestTarefaPorVoz_VenceNoDiaDito(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	_, fazer, err := prepararTarefaVoz(dependencias{pool: pool}).Preparar(t.Context(), atendente(t, pool, tenant),
		map[string]any{"titulo": "Protocolar recurso", "prazo": "2027-01-20"})
	if err != nil || fazer == nil {
		t.Fatalf("preparar = %v", err)
	}
	if _, err := fazer(t.Context()); err != nil {
		t.Fatal(err)
	}
	var dia string
	if err := pool.QueryRow(t.Context(), `SELECT to_char(prazo AT TIME ZONE 'America/Sao_Paulo', 'YYYY-MM-DD') FROM tarefas
		WHERE tenant_id = $1 AND descricao = 'Protocolar recurso'`, tenant).Scan(&dia); err != nil {
		t.Fatal(err)
	}
	if dia != "2027-01-20" {
		t.Errorf("prazo = %s, quer 2027-01-20", dia)
	}
}

// vozDeTeste é a voz de uma pessoa sobre o banco: as ferramentas, as falas gravadas na conversa e as Ações do Caco.
type vozDeTeste struct {
	pool  *pgxpool.Pool
	quem  sessao.Identidade
	nomes chat.Nomes
	voz   cacoproativo.VozAoVivo
}

func ligar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade) vozDeTeste {
	t.Helper()
	u, mi := usuario.New(pool), minutas.New(pool, nil, nil)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	mi.LigarFila(fila)
	ag, err := agenda.New(pool, nil, nil, []byte("chave-do-state"))
	if err != nil {
		t.Fatal(err)
	}
	d := dependencias{pool: pool, usuarios: u, m: modulos{minutas: mi, agenda: ag}, cfg: configDeTeste(t)}
	return vozDeTeste{pool, quem, u.Nomes, cacoproativo.VozAoVivo{Acoes: acoesDaVoz(d), Propostas: &cacoproativo.Propostas{}, Leituras: leiturasDaVoz(d),
		Conversa: func(ctx context.Context, quem sessao.Identidade) (string, error) {
			c, _, err := chat.AbrirConversaDoAgente(ctx, pool, u.Nomes, quem)
			return c.ID, err
		},
		Falas: func(ctx context.Context, quem sessao.Identidade, conversa string, desde time.Time) ([]fala.FalaDaSessao, error) {
			return chat.FalasDesde(ctx, pool, quem, conversa, desde)
		}}}
}

func (l vozDeTeste) usar(t *testing.T, nome string, args map[string]any) string {
	t.Helper()
	r, err := l.voz.Executar(t.Context(), l.quem, nome, args)
	if err != nil {
		t.Fatalf("%s: %v", nome, err)
	}
	return r
}

func (l vozDeTeste) falar(t *testing.T, papel, texto string) {
	t.Helper()
	if err := chat.GravarFalas(t.Context(), l.pool, l.nomes, l.quem, []chat.FalaAoVivo{{Papel: papel, Texto: texto}}); err != nil {
		t.Fatal(err)
	}
}

// propor devolve o id da proposta e o resumo que o Caco lê.
func (l vozDeTeste) propor(t *testing.T, args map[string]any) (id, resumo string) {
	t.Helper()
	r := l.usar(t, "propor_acao", args)
	cabeca, _, _ := strings.Cut(strings.TrimPrefix(r, "Proposta "), "\n")
	id, resumo, ok := strings.Cut(cabeca, ": ")
	if !ok {
		t.Fatalf("sem proposta: %q", r)
	}
	return id, resumo
}

func (l vozDeTeste) contar(t *testing.T, sql string) (n int) {
	t.Helper()
	if err := l.pool.QueryRow(t.Context(), sql, l.quem.TenantID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const acoesDoEscritorio = `SELECT count(*) FROM caco_acoes WHERE tenant_id = $1`

// Spec 113, item 5: o sim dito antes da proposta e o não depois dela não gravam; o sim depois da leitura grava uma vez.
func TestVozDoCaco_SoOSimDaConversaGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	l := ligar(t, pool, atendente(t, pool, tenant))
	const tarefas = `SELECT count(*) FROM tarefas WHERE tenant_id = $1`
	l.falar(t, "caco", "Vou criar a tarefa ligar para a perícia para você. Confirma?")
	l.falar(t, "usuario", "Sim.")
	id, resumo := l.propor(t, map[string]any{"tipo": "criar_tarefa", "titulo": "ligar para a perícia"})
	confirmar := func(quer int) {
		t.Helper()
		r := l.usar(t, "confirmar_acao", map[string]any{"id": id})
		if n, a := l.contar(t, tarefas), l.contar(t, acoesDoEscritorio); n != quer || a != quer || (quer == 0) != strings.Contains(r, "nada foi gravado") {
			t.Fatalf("tarefas = %d, ações = %d, quer %d: %s", n, a, quer, r)
		}
	}
	confirmar(0)
	l.falar(t, "caco", resumo+" Confirma?")
	l.falar(t, "usuario", "Não.")
	confirmar(0)
	l.falar(t, "caco", resumo+" Confirma?")
	l.falar(t, "usuario", "Pode sim.")
	confirmar(1)
	confirmar(1)
}

// Spec 113, item 6: cada ação da voz aparece em Ações do Caco com quem pediu e aceitou, e o Desfazer dela funciona.
func TestVozDoCaco_AcaoRegistradaComDesfazer(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, usuario := escritorioDoClickUp(t, pool)
	gravarTeste(t, pool, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '50012345620264047000')`, tenant)
	gravarTeste(t, pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente de Teste')`, tenant)
	gravarTeste(t, pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5571900000000', 'Contato de Teste')`, tenant)
	quem := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Admin}
	l := ligar(t, pool, quem)
	mux := http.NewServeMux()
	for _, r := range agente.RotasCaco(validadorComPapel{papel: sessao.Admin, tenant: tenant}, pool) {
		mux.Handle(r.Metodo+" "+r.Caminho, r.Handler)
	}
	chamar := func(metodo, caminho string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, nil)
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "x"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	for _, c := range []struct {
		args       map[string]any
		tipo, abre string
		sql        string // o que a ação deixou de pé
		desfaz     bool
	}{
		{map[string]any{"tipo": "criar_tarefa", "titulo": "ligar para a perícia"}, "criar_tarefa", "Criei a tarefa",
			`SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND descricao = 'ligar para a perícia'`, true},
		{map[string]any{"tipo": "criar_prazo", "cnj": "5001234-56.2026.4.04.7000", "data": time.Now().AddDate(0, 0, 10).Format(time.DateOnly), "texto": "juntar documento"},
			"criar_prazo", "Lancei o prazo", `SELECT count(*) FROM prazos WHERE tenant_id = $1`, true},
		{map[string]any{"tipo": "criar_pendencia", "cliente": "Cliente de Teste", "texto": "falta o comprovante"}, "registrar_pendencia", "Registrei na pasta",
			`SELECT count(*) FROM pendencias_cliente WHERE tenant_id = $1 AND resolvida_em IS NULL`, true},
		{map[string]any{"tipo": "pedir_minuta", "contato": "Contato de Teste", "titulo": "Recurso inominado"}, "avisar", "Pedi o rascunho",
			`SELECT count(*) FROM minutas WHERE tenant_id = $1`, false},
	} {
		t.Run(c.args["tipo"].(string), func(t *testing.T) {
			l := l
			id, resumo := l.propor(t, c.args)
			l.falar(t, "caco", resumo+" Confirma?")
			l.falar(t, "usuario", "Confirmo.")
			if r := l.usar(t, "confirmar_acao", map[string]any{"id": id}); !strings.HasPrefix(r, "Feito: ") || l.contar(t, c.sql) != 1 {
				t.Fatalf("não gravou: %s", r)
			}
			var lista struct {
				Itens []struct {
					ID, Tipo, Resumo string
					PodeDesfazer     bool
				}
			}
			if err := json.Unmarshal(chamar(http.MethodGet, "/v1/caco/acoes").Body.Bytes(), &lista); err != nil || len(lista.Itens) == 0 {
				t.Fatalf("ações = %+v, %v", lista, err)
			}
			a := lista.Itens[0]
			if a.Tipo != c.tipo || !strings.HasPrefix(a.Resumo, c.abre) || !strings.HasSuffix(a.Resumo, "pedido e aceito por Ana Souza, por voz") || a.PodeDesfazer != c.desfaz {
				t.Errorf("ação = %+v", a)
			}
			if !c.desfaz {
				return
			}
			if w := chamar(http.MethodPost, "/v1/caco/acoes/"+a.ID+"/desfazer"); w.Code != http.StatusNoContent || l.contar(t, c.sql) != 0 {
				t.Errorf("desfazer = %d %s, sobrou %d", w.Code, w.Body, l.contar(t, c.sql))
			}
		})
	}
}

// Ação e registro gravam juntos: sem o registro, a tarefa não fica; sem a minuta, o registro não fica.
func TestVozDoCaco_AcaoERegistroJuntosOuNada(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	l := ligar(t, pool, atendente(t, pool, tenant))
	gravarTeste(t, pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5571900000000', 'Contato de Teste')`, tenant)
	id, resumo := l.propor(t, map[string]any{"tipo": "pedir_minuta", "contato": "Contato de Teste", "titulo": strings.Repeat("t", 5000)})
	l.falar(t, "caco", resumo)
	l.falar(t, "usuario", "Sim.")
	if r := l.usar(t, "confirmar_acao", map[string]any{"id": id}); !strings.Contains(r, "nada foi feito") || l.contar(t, acoesDoEscritorio) != 0 {
		t.Errorf("a minuta recusada deixou registro: %s", r)
	}
	gravarTeste(t, pool, `ALTER TABLE caco_acoes ADD CONSTRAINT so_no_teste CHECK (resumo NOT LIKE '%recusar o registro%')`)
	defer gravarTeste(t, pool, `ALTER TABLE caco_acoes DROP CONSTRAINT so_no_teste`)
	id, resumo = l.propor(t, map[string]any{"tipo": "criar_tarefa", "titulo": "recusar o registro"})
	l.falar(t, "caco", resumo)
	l.falar(t, "usuario", "Sim.")
	if r := l.usar(t, "confirmar_acao", map[string]any{"id": id}); !strings.Contains(r, "nada foi feito") || l.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`) != 0 {
		t.Errorf("a tarefa ficou sem registro: %s", r)
	}
}

// operacaoDita é o que a voz devolve de ver_operacao, já sem o delimitador; JSON cortado no meio reprova.
type operacaoDita struct {
	Visao  string
	Partes []struct {
		Nome               string
		Total, ForaDaLista int
		Itens              []struct{ Nome string }
	}
}

func (l vozDeTeste) operacao(t *testing.T, assunto, pessoa string) (o operacaoDita, texto string) {
	t.Helper()
	texto = l.usar(t, "ver_operacao", map[string]any{"assunto": assunto, "pessoa": pessoa})
	if ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}"); ini >= 0 {
		if err := json.Unmarshal([]byte(texto[ini:fim+1]), &o); err != nil {
			t.Fatalf("resposta cortada: %v\n%s", err, texto)
		}
	}
	return o, texto
}

// Spec 113, item 7: a voz vê a operação como o chat. O atendente recebe só as próprias tarefas atrasadas, o admin recebe todas,
// e o total sobrevive ao corte da fala.
func TestVozDoCaco_VerOperacao(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, usuario := escritorioDoClickUp(t, pool)
	eu, colega := atendente(t, pool, tenant), atendente(t, pool, tenant)
	gravarTeste(t, pool, `UPDATE usuarios SET nome = 'Carla' WHERE tenant_id = $1 AND id = $2`, tenant, colega.UsuarioID)
	atrasar := func(quem pgtype.UUID, n int, nome string) {
		gravarTeste(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, prazo)
			SELECT $1, $2 || g || repeat(' texto comprido', 9), 'pessoa', $3, now() - g * interval '1 day' FROM generate_series(1, $4::int) g`, tenant, nome, quem, n)
	}
	atrasar(eu.UsuarioID, 25, "minha-")
	atrasar(colega.UsuarioID, 40, "do-colega-")
	atrasadas := func(quem sessao.Identidade, assunto string) (int, string) {
		t.Helper()
		o, texto := ligar(t, pool, quem).operacao(t, assunto, "")
		for _, p := range o.Partes {
			if p.Total != p.ForaDaLista+len(p.Itens) {
				t.Errorf("%s: total %d, fora %d, itens %d", p.Nome, p.Total, p.ForaDaLista, len(p.Itens))
			}
			if p.Nome == "tarefas atrasadas" || p.Nome == "prazo vencido" {
				return p.Total, texto
			}
		}
		t.Fatalf("sem a parte das atrasadas: %s", texto)
		return 0, ""
	}
	admin := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Admin}
	for _, assunto := range []string{"atrasadas", "riscos"} {
		if n, texto := atrasadas(eu, assunto); n != 25 || !strings.Contains(texto, "minha-") || strings.Contains(texto, "do-colega-") {
			t.Errorf("%s do atendente: total %d, quer 25 sem as do colega\n%s", assunto, n, texto)
		}
		if n, texto := atrasadas(admin, assunto); n != 65 {
			t.Errorf("%s do admin: total %d, quer 65\n%s", assunto, n, texto)
		}
	}
	if _, texto := ligar(t, pool, eu).operacao(t, "atrasadas", "Carla"); !strings.Contains(texto, "só a administração vê") || strings.Contains(texto, "do-colega-") {
		t.Errorf("atendente pediu as do colega: %s", texto)
	}
	gravarTeste(t, pool, `WITH c AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente de Teste') RETURNING tenant_id, id)
		INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao, criado_em)
		SELECT tenant_id, id, 'outro', 'pendência ' || g || repeat(' texto comprido', 9), now() - g * interval '1 day' FROM c, generate_series(1, 40) g`, tenant)
	if o, texto := ligar(t, pool, eu).operacao(t, "pendencias", ""); len(o.Partes) != 1 || o.Partes[0].Total != 40 || len(o.Partes[0].Itens) == 0 ||
		!strings.HasPrefix(o.Partes[0].Itens[0].Nome, "pendência 40 ") {
		t.Errorf("pendências por voz: %s", texto)
	}
	if o, texto := ligar(t, pool, admin).operacao(t, "hoje", "todos"); len(o.Partes) < 4 {
		t.Errorf("hoje com %d partes: %s", len(o.Partes), texto)
	}
}

// O processo lido por voz diz quem responde por ele, como no chat.
func TestVozDoCaco_VerProcessoDizQuemResponde(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, usuario := escritorioDoClickUp(t, pool)
	gravarTeste(t, pool, `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5571900000000', 'Contato de Teste') RETURNING id),
		cl AS (INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, 'Cliente de Teste', $2) RETURNING id),
		li AS (INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) SELECT $1, cl.id, ct.id FROM cl, ct)
		INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) SELECT $1, '50012345620264047000', id, 'equipe' FROM ct`, tenant, usuario)
	l := ligar(t, pool, sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Admin})
	if r := l.usar(t, "ver_processo", map[string]any{"processo": "5001234-56.2026.4.04.7000"}); !strings.Contains(r, `"responsaveis":["Ana Souza"]`) {
		t.Errorf("sem quem responde: %s", r)
	}
}
