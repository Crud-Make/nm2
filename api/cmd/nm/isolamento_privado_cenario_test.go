package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// quemIsolado é uma pessoa do teste; ve diz se a regra do espaço privado (055-A1) deixa ver o canário.
type quemIsolado struct {
	nome, tenant, id string
	ve               bool
}

// cenarioIsolado é o escritório com o espaço privado cheio de canários, gravado direto no banco como dado antigo.
type cenarioIsolado struct {
	pool     *pgxpool.Pool
	midiaDir string
	tenant   string
	sufixo   string // único por rodada: o banco de teste é compartilhado
	pessoas  []quemIsolado
	// ids por segmento do caminho ("tarefas", "listas"...); alvo são os privados, que as escritas atacam.
	ids, alvo map[string][]string
	canarios  map[string]string // campo → marca que só o dado privado tem
}

// termo é a palavra comum a todo texto privado: a busca usa ela, e a marca denuncia o vazamento mesmo se a rota ecoar q.
func (c *cenarioIsolado) termo() string { return "busca" + c.sufixo }

// texto devolve o texto privado do campo e registra a marca dele.
func (c *cenarioIsolado) texto(campo string) string {
	c.canarios[campo] = "canario" + campo + c.sufixo
	return c.termo() + " " + c.canarios[campo]
}

func (c *cenarioIsolado) novo(t *testing.T, sql string, args ...any) (id string) {
	t.Helper()
	if err := c.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("%v em %s", err, sql)
	}
	return id
}

func (c *cenarioIsolado) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := c.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%v em %s", err, sql)
	}
}

func (c *cenarioIsolado) pessoa(nome string) quemIsolado {
	for _, q := range c.pessoas {
		if q.nome == nome {
			return q
		}
	}
	panic("pessoa desconhecida: " + nome)
}

// entrar grava uma sessão nova no banco: o limite de pedidos é por sessão, e a varredura troca de sessão ao batê-lo.
func (c *cenarioIsolado) entrar(t *testing.T, q quemIsolado) *http.Cookie {
	t.Helper()
	token := rand.Text()
	c.exec(t, `INSERT INTO sessoes (tenant_id, usuario_id, token_hash, expira_em, expira_absoluta_em)
		VALUES ($1, $2, $3, now() + interval '1 hour', now() + interval '1 hour')`, q.tenant, q.id, sessao.HashToken(token))
	return &http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func novoCenarioIsolado(t *testing.T, pool *pgxpool.Pool, midiaDir string) *cenarioIsolado {
	t.Helper()
	aleatorio := make([]byte, 5)
	_, _ = rand.Read(aleatorio) // nunca falha (crypto/rand)
	c := &cenarioIsolado{pool: pool, midiaDir: midiaDir, sufixo: hex.EncodeToString(aleatorio),
		ids: map[string][]string{}, alvo: map[string][]string{}, canarios: map[string]string{}}
	c.tenant = c.novo(t, `INSERT INTO tenants (nome) VALUES ('Escritório A') RETURNING id::text`)
	outro := c.novo(t, `INSERT INTO tenants (nome) VALUES ('Escritório B') RETURNING id::text`)
	for _, p := range []struct {
		nome, tenant string
		papel        sessao.Papel
		ve           bool
	}{
		{"admin", c.tenant, sessao.Admin, true}, {"gestor", c.tenant, sessao.Gestor, true}, {"membro", c.tenant, sessao.Atendente, true},
		{"fora", c.tenant, sessao.Atendente, false}, {"responsavel", c.tenant, sessao.Atendente, false}, {"outro", outro, sessao.Admin, false},
	} {
		id := c.novo(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, $2, $3, $4, 'x') RETURNING id::text`,
			p.tenant, p.nome+c.sufixo+"@exemplo.invalid", "Pessoa "+p.nome, string(p.papel))
		c.pessoas = append(c.pessoas, quemIsolado{p.nome, p.tenant, id, p.ve})
	}
	c.ids["usuarios"] = []string{c.pessoa("responsavel").id}
	c.ids["disponibilidade"] = c.ids["usuarios"]
	c.semearPasta(t)
	c.semearArvore(t)
	c.semearTarefas(t)
	c.semearFicha(t)
	c.semearLigacoes(t)
	c.semearHistoricos(t)
	return c
}

// semearPasta cria o cliente, o processo, a audiência, o contato e a conversa, abertos a todos, que as tarefas citam.
func (c *cenarioIsolado) semearPasta(t *testing.T) {
	t.Helper()
	contato := c.novo(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, 'Contato') RETURNING id::text`, c.tenant, c.sufixo)
	cliente := c.novo(t, `INSERT INTO clientes (tenant_id, nome, area) VALUES ($1, 'Cliente', 'civel') RETURNING id::text`, c.tenant)
	processo := c.novo(t, `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) VALUES ($1, '00000000000000000001', $2, 'equipe') RETURNING id::text`, c.tenant, contato)
	c.exec(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3)`, c.tenant, cliente, contato)
	c.ids["contatos"], c.ids["clientes"], c.ids["processos"] = []string{contato}, []string{cliente}, []string{processo}
	c.ids["conversas"] = []string{c.novo(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', now()) RETURNING id::text`, c.tenant, contato)}
	c.ids["audiencias"] = []string{c.novo(t, `INSERT INTO audiencias (tenant_id, cliente_id, processo_id, tipo, data_hora, criado_por)
		VALUES ($1, $2, $3, 'instrucao', now() + interval '1 hour', $4) RETURNING id::text`, c.tenant, cliente, processo, c.pessoa("admin").id)}
}

// semearArvore cria o espaço aberto e o privado, cada um com pasta, lista e status; só o membro está em espacos_membros.
func (c *cenarioIsolado) semearArvore(t *testing.T) {
	t.Helper()
	no := func(privado bool, espaco, pasta, lista, status string) {
		e := c.novo(t, `INSERT INTO espacos (tenant_id, nome, ordem, privado, padrao) VALUES ($1, $2, CASE WHEN $3 THEN 'b' ELSE 'a' END, $3, NOT $3) RETURNING id::text`, c.tenant, espaco, privado)
		p := c.novo(t, `INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, $3, 'a') RETURNING id::text`, c.tenant, e, pasta)
		l := c.novo(t, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem, entrada) VALUES ($1, $2, $3, 'a', NOT $4) RETURNING id::text`, c.tenant, e, lista, privado)
		naPasta := c.novo(t, `INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem, sprint_numero, sprint_inicio, sprint_fim, sprint_estado)
			VALUES ($1, $2, $3, $4, 'b', 1, current_date - 1, current_date + 6, 'atual') RETURNING id::text`, c.tenant, e, p, lista)
		c.exec(t, `INSERT INTO sprints_config (tenant_id, pasta_id, espaco_id) VALUES ($1, $2, $3)`, c.tenant, p, e)
		c.exec(t, `INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem)
			VALUES ($1, $2, $3, 'nao_iniciado', 0), ($1, $2, 'Fazendo', 'ativo', 1), ($1, $2, 'Feito', 'fechado', 2)`, c.tenant, e, status)
		chave := map[bool]string{false: "statusAberto", true: "statusPrivado"}[privado]
		c.ids[chave] = []string{c.novo(t, `SELECT id::text FROM status_tarefa WHERE espaco_id = $1 AND ordem = 1`, e)}
		c.ids["espacos"], c.ids["pastas"] = append(c.ids["espacos"], e), append(c.ids["pastas"], p)
		c.ids["listas"] = append(c.ids["listas"], l, naPasta)
		if privado {
			c.alvo["espacos"], c.alvo["pastas"], c.alvo["listas"] = []string{e}, []string{p}, []string{l}
			c.exec(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3)`, c.tenant, e, c.pessoa("membro").id)
		}
	}
	no(false, "Equipe", "Pasta aberta", "Entrada", "A fazer")
	// 40 caracteres é o máximo do nome do status: a marca vai sozinha
	c.texto("status")
	no(true, c.texto("espaco"), c.texto("pasta"), c.texto("lista"), c.canarios["status"])
}

// tarefaIsolada é o que muda de uma tarefa para outra; o resto é igual para todas aparecerem nos mesmos lugares.
type tarefaIsolada struct {
	chave, descricao, lista, pai, tipo string
	prazo                              time.Duration
	concluida                          bool
}

func (c *cenarioIsolado) tarefa(t *testing.T, x tarefaIsolada) string {
	t.Helper()
	resp := c.pessoa("responsavel").id
	id := c.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, tarefa_pai_id, tipo, prazo, inicio, duracao_min,
			responsavel_id, prioridade, cliente_id, processo_id, contato_id, criada_por, atualizada_em, status, concluida_em, concluida_por)
		SELECT $1, $2, 'pessoa', l.id, s.id, nullif($4, '')::uuid, $5, now() + $6::interval,
			CASE WHEN $5 = 'reuniao' THEN now() + $6::interval END, CASE WHEN $5 = 'reuniao' THEN 30 END,
			$7, 'urgente', $8, $9, $10, $11, now() - interval '25 hours',
			CASE WHEN $12 THEN 'concluida' ELSE 'pendente' END, CASE WHEN $12 THEN now() END, CASE WHEN $12 THEN $7::uuid END
		FROM listas l JOIN status_tarefa s ON s.espaco_id = l.espaco_id AND s.ordem = CASE WHEN $12 THEN 2 ELSE 0 END
		WHERE l.id = $3 RETURNING id::text`,
		c.tenant, x.descricao, x.lista, x.pai, x.tipo, x.prazo, resp, c.ids["clientes"][0], c.ids["processos"][0], c.ids["contatos"][0],
		c.pessoa("membro").id, x.concluida)
	c.exec(t, `INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) VALUES ($1, $2, $3)`, c.tenant, id, resp)
	c.ids["tarefas"] = append(c.ids["tarefas"], id)
	c.ids[x.chave] = []string{id}
	return id
}

func (c *cenarioIsolado) semearTarefas(t *testing.T) {
	t.Helper()
	aberta, privada := c.ids["listas"][0], c.alvo["listas"][0]
	mae := c.tarefa(t, tarefaIsolada{chave: "mae", descricao: "Mãe aberta", lista: aberta, tipo: "tarefa", prazo: 72 * time.Hour})
	principal := c.tarefa(t, tarefaIsolada{chave: "principal", descricao: c.texto("titulo"), lista: privada, tipo: "tarefa", prazo: 96 * time.Hour})
	for _, x := range []tarefaIsolada{
		{chave: "subtarefa", descricao: c.texto("subtarefa"), pai: mae, tipo: "tarefa", prazo: 80 * time.Hour},
		{chave: "atrasada", descricao: c.texto("atrasada"), tipo: "tarefa", prazo: -26 * time.Hour},
		{chave: "fatal", descricao: c.texto("fatal"), tipo: "tarefa", prazo: 20 * time.Hour},
		{chave: "reuniao", descricao: c.texto("reuniao"), tipo: "reuniao", prazo: 2 * time.Minute},
		{chave: "concluida", descricao: c.texto("concluida"), tipo: "tarefa", prazo: time.Hour, concluida: true},
	} {
		x.lista = privada
		c.tarefa(t, x)
	}
	c.tarefa(t, tarefaIsolada{chave: "filhaAberta", descricao: "Filha aberta de mãe privada", lista: aberta, pai: principal, tipo: "tarefa", prazo: 90 * time.Hour})
	c.alvo["tarefas"] = []string{principal, c.ids["subtarefa"][0], c.ids["reuniao"][0]}
}

// anexo grava a linha e o arquivo no disco, com a marca no nome e no conteúdo.
func (c *cenarioIsolado) anexo(t *testing.T, tarefa string) string {
	t.Helper()
	dados := []byte("conteúdo " + c.texto("arquivo"))
	nome, soma := c.texto("anexo")+".txt", sha256.Sum256(dados)
	midia := c.novo(t, `INSERT INTO midias (tenant_id, mime, tamanho, nome_arquivo, sha256, estado) VALUES ($1, 'text/plain', $2, $3, $4, 'disponivel') RETURNING id::text`,
		c.tenant, len(dados), nome, hex.EncodeToString(soma[:]))
	dir := filepath.Join(c.midiaDir, c.tenant)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, midia), dados, 0o600); err != nil {
		t.Fatal(err)
	}
	return c.novo(t, `INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome, enviado_por) VALUES ($1, $2, $3, $4, $5) RETURNING id::text`,
		c.tenant, tarefa, midia, nome, c.pessoa("membro").id)
}
