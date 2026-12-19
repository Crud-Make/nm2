package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Recursos do B das features de dezembro (custos, listas, foto, caixas do Outlook, funil, reunião de venda e
// marcações da conversa): o A recebe 404 igual ao inexistente.
func init() {
	for caminho, f := range map[string]fabrica{
		"/v1/conversas/{id}/arquivada":        conversaDoB,
		"/v1/conversas/{id}/favorita":         conversaDoB,
		"/v1/conversas/{id}/fixada":           conversaDoB,
		"/v1/conversas/{id}/silenciada":       conversaDoB,
		"/v1/conversas/{id}/arquivos":         conversaDoB,
		"/v1/movimentacoes/{id}/ciencia":      movimentacaoDoB,
		"/v1/contatos/{id}/playbook":          contatoDoB,
		"/v1/contatos/{id}/historico-etapas":  contatoDoB,
		"/v1/contatos/{id}/reunioes-venda":    contatoDoB,
		"/v1/reunioes-venda/{id}":             reuniaoVendaDoB,
		"/v1/reunioes-venda/{id}/analise":     reuniaoVendaDoB,
		"/v1/reunioes-venda/{id}/tarefas":     reuniaoVendaDoB,
		"/v1/reunioes-venda/{id}/transcricao": reuniaoVendaDoB,
		"/v1/etapas-funil/{id}":               etapaFunilDoB,
		"/v1/playbooks/{etapaId}":             etapaFunilDoB,
		"/v1/custos/cartoes/{id}":             cartaoDoB,
		"/v1/custos/servicos/{id}":            custoDoB,
		"/v1/listas/opcoes/{id}":              opcaoListaDoB,
		"/v1/conexoes/outlook/caixas/{id}":    caixaOutlookDoB,
		"/v1/usuarios/{id}/foto":              usuarioDoB,
		"/v1/usuarios/{id}":                   usuarioDoB,
	} {
		fabricas[caminho] = f
	}
}

const tenantDoBSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id) `

func reuniaoVendaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`, c AS (INSERT INTO contatos (tenant_id, canal, id_externo)
			SELECT id, 'whatsapp', '5500000000002' FROM t RETURNING tenant_id, id)
		INSERT INTO reunioes_venda (tenant_id, contato_id, titulo, transcricao, criado_por)
		SELECT tenant_id, id, 'B', 'transcrição do B', uuidv7() FROM c RETURNING id`)
}

func etapaFunilDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO etapas_funil (tenant_id, chave, rotulo, ordem, propria)
		SELECT id, 'etapa_b', 'Etapa B', 0, true FROM t RETURNING id`)
}

func cartaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO cartoes_conta (tenant_id, apelido) SELECT id, 'B' FROM t RETURNING id`)
}

func custoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO custos_plataforma (tenant_id, servico, moeda, ciclo)
		SELECT id, 'B', 'BRL', 'mensal' FROM t RETURNING id`)
}

func opcaoListaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO listas_opcoes (tenant_id, tipo, chave, rotulo, propria)
		SELECT id, 'motivo_perda', 'do_b', 'B', true FROM t RETURNING id`)
}

func caixaOutlookDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO caixas_movimentacao (tenant_id, nome, email_origem)
		SELECT id, 'B', 'caixa-' || uuidv7() || '@b.invalid' FROM t RETURNING id`)
}

func usuarioDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, 'foto-' || uuidv7() || '@b.invalid', 'B', 'admin', 'x' FROM t RETURNING id`)
}
