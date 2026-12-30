package dossie

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

const (
	cpfDaMaria = "52998224725"
	cnjDaMaria = "50012345620264047000"
)

type cenario struct {
	pool               *pgxpool.Pool
	tenant, ana, maria pgtype.UUID
	admin              sessao.Identidade
	tarefa, noProcesso pgtype.UUID
}

// escritorio cria o escritório com a Ana (admin) e a pasta da Maria Souza, vazia.
func escritorio(t *testing.T) cenario {
	t.Helper()
	c := cenario{pool: testebanco.Pool(t)}
	c.tenant, c.ana = importadateste.EscritorioDoClickUp(t, c.pool)
	c.admin = sessao.Identidade{TenantID: c.tenant, UsuarioID: c.ana, Papel: sessao.Admin}
	c.maria = c.id(t, `INSERT INTO clientes (tenant_id, nome, cpf_cnpj, advogado_id, status, criado_em)
		VALUES ($1, 'Maria Souza', $2, $3, 'em_andamento', '2026-01-05T15:00:00Z') RETURNING id`, cpfDaMaria, c.ana)
	return c
}

// comHistorico põe na pasta da Maria um fato de cada tipo, com datas diferentes.
func (c *cenario) comHistorico(t *testing.T) {
	t.Helper()
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, status, concluida_em, concluida_por, criada_em)
		VALUES ($1, $2, 'Pedir CNIS', 'pessoa', 'concluida', '2026-03-01T13:00:00Z', $3, '2026-02-01T13:00:00Z')`, c.maria, c.ana)
	c.tarefa = c.id(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, criada_em, responsavel_id, prioridade)
		VALUES ($1, $2, 'Protocolar o benefício', 'pessoa', '2026-02-10T13:00:00Z', $3, 'alta') RETURNING id`, c.maria, c.ana)
	c.gravar(t, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em)
		VALUES ($1, $2, $3, 'Entrei no Meu INSS, senha: Segredo@123', '2026-03-05T13:00:00Z')`, c.tarefa, c.ana)
	c.gravar(t, `INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao, criado_em, resolvida_em, resolvida_por) VALUES
		($1, $2, 'outro', 'Falta a procuração', '2026-02-20T13:00:00Z', NULL, NULL),
		($1, $2, 'outro', 'Conferir o endereço', '2026-02-20T13:00:00Z', '2026-03-03T13:00:00Z', $3)`, c.maria, c.ana)
	c.gravar(t, `INSERT INTO clientes_historico (tenant_id, cliente_id, acao, depois, autor_nome)
		VALUES ($1, $2, 'pendencia_registrada', '{"tipo":"outro","texto":"Falta a procuração"}', 'Caco')`, c.maria)
	c.gravar(t, `INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem) VALUES ($1, $2, 'BPC', 'Laudo médico', 1)`, c.maria)
	contato := c.id(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900000000', 'Maria') RETURNING id`)
	c.gravar(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3)`, c.maria, contato)
	c.noProcesso = c.id(t, `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por, parte_contraria)
		VALUES ($1, $2, $3, 'equipe', 'INSS') RETURNING id`, cnjDaMaria, contato)
	c.gravar(t, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
		VALUES ($1, $2, 'manual', '2026-02-15T13:00:00Z', '2026-02-15', 'Petição inicial protocolada', $3)`, c.noProcesso, c.ana)
	andamento := c.id(t, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo, remetente, assunto, recebido_em, data_movimento, texto)
		VALUES ($1, $2, 'email', uuidv7()::text, 'tj@tj.jus.br', 'Intimação', '2026-03-10T13:00:00Z', '2026-03-10', 'Intimação para réplica') RETURNING id`, c.noProcesso)
	c.gravar(t, `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
		VALUES ($1, $2, 15, false, (now() AT TIME ZONE 'America/Sao_Paulo')::date - 2)`, andamento)
	c.gravar(t, `INSERT INTO audiencias (tenant_id, cliente_id, processo_id, tipo, data_hora, status, advogado_id, criado_por) VALUES
		($1, $2, $3, 'conciliacao', '2026-02-28T13:00:00Z', 'realizada', $4, $4),
		($1, $2, $3, 'una', now() + interval '5 days', 'agendada', $4, $4),
		($1, $2, $3, 'una', now() + interval '6 days', 'cancelada', $4, $4)`, c.maria, c.noProcesso, c.ana)
}

// importado põe o que a importação do ClickUp grava sozinha, mais novo que tudo o que alguém fez.
func (c *cenario) importado(t *testing.T) {
	t.Helper()
	c.gravar(t, `WITH m AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
		INSERT INTO anexos_cliente (tenant_id, cliente_id, midia_id, nome, origem, enviado_por, criado_em)
		SELECT $1, $2, id, 'CNIS.pdf', 'importacao', $3, '2026-12-01T13:00:00Z' FROM m`, c.maria, c.ana)
	c.gravar(t, `WITH t AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, chave_origem, motivo, status, concluida_em, criada_em)
			VALUES ($1, $2, 'Tarefa antiga', 'importacao', 'clickup:86antiga', 'Importada', 'concluida', '2026-12-02T13:00:00Z', '2026-12-02T13:00:00Z') RETURNING id)
		INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em)
		SELECT $1, id, $3, 'Comentário antigo', '2026-12-02T13:00:00Z' FROM t`, c.maria, c.ana)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, chave_origem, motivo, criada_em)
		VALUES ($1, $2, 'Aberta no ClickUp', 'importacao', '86aberta', 'Importada', '2026-11-01T13:00:00Z')`, c.maria)
}

func (c *cenario) gravar(t *testing.T, sql string, args ...any) {
	t.Helper()
	importadateste.Gravar(t, c.pool, sql, append([]any{c.tenant}, args...)...)
}

func (c *cenario) id(t *testing.T, sql string, args ...any) (id pgtype.UUID) {
	t.Helper()
	if err := c.pool.QueryRow(t.Context(), sql, append([]any{c.tenant}, args...)...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (c *cenario) ler(t *testing.T, quem sessao.Identidade, termo string) Historico {
	t.Helper()
	return c.pagina(t, quem, acervo.PedidoDoHistorico{Cliente: termo})
}

func (c *cenario) pagina(t *testing.T, quem sessao.Identidade, p acervo.PedidoDoHistorico) Historico {
	t.Helper()
	h, err := Ler(t.Context(), c.pool, quem, p)
	if err != nil {
		t.Fatalf("ler %+v: %v", p, err)
	}
	if len(h.NaoLido) != 0 {
		t.Fatalf("não leu %v", h.NaoLido)
	}
	return h
}
