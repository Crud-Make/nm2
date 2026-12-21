package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Rotas com {id} que entraram sem fábrica: recurso do B pedido pelo A dá 404.
// Rota com dois parâmetros recebe o mesmo id do B nos dois: o primeiro (o dono) já não é do A.
func init() {
	for _, c := range []string{"/acervo", "/acervo/{fid}", "/definitivo", "/atividade", "/historico", "/historico-importado",
		"/pendencias", "/pendencias/{pid}/resolver", "/anexos/{aid}", "/importacao-clickup", "/processamento"} {
		fabricas["/v1/clientes/{id}"+c] = clienteDoB
	}
	for _, c := range []string{"/docx", "/pdf", "/reescrever-trecho", "/ajustar"} {
		fabricas["/v1/documentos-producao/{id}"+c] = documentoProducaoDoB
	}
	fabricas["/v1/documentos-minuta/{id}/imagem"] = documentoMinutaDoB
	fabricas["/v1/contatos/{id}/documentos-minuta/print"] = contatoDoB
	fabricas["/v1/minutas/{id}/consenso"] = minutaDoB
	fabricas["/v1/reunioes-venda/{id}/chave-transcricao"] = reuniaoVendaDoB
	fabricas["/v1/agenda/disponibilidade/{id}"] = usuarioDoB
	fabricas["/v1/teses-minuta/{id}"] = teseMinutaDoB
	fabricas["/v1/pesquisas-profundas/{id}"] = pesquisaProfundaDoB
	fabricas["/v1/pesquisas-profundas/{id}/relatorio"] = pesquisaProfundaDoB
	fabricas["/v1/caco/acoes/{id}/desfazer"] = acaoCacoDoB
	fabricas["/v1/chat/mensagens/{id}/voz"] = mensagemDoChatDoB
	fabricas["/v1/caco/mensagens/{id}/avaliacao"] = mensagemDoChatDoB
	fabricas["/v1/contatos/{id}/documentos-minuta/drive"] = contatoDoB
	fabricas["/v1/grupos-clientes/{id}"] = grupoClientesDoB
}

const usuarioDoBSQL = tenantDoBSQL + `, u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
	SELECT id, 'gate-' || uuidv7() || '@b.invalid', 'B', 'admin', 'x' FROM t RETURNING tenant_id, id) `

func teseMinutaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, usuarioDoBSQL+`INSERT INTO teses_minuta (tenant_id, titulo, area, texto, criado_por)
		SELECT tenant_id, 'tese B', 'civel', 'texto B', id FROM u RETURNING id`)
}

func pesquisaProfundaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, usuarioDoBSQL+`INSERT INTO pesquisas_profundas (tenant_id, pergunta, chave_idempotencia, criado_por, estado)
		SELECT tenant_id, 'pergunta B', uuidv7(), id, 'concluida' FROM u RETURNING id`)
}

func acaoCacoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, chave)
		SELECT id, uuidv7(), 'mover_etapa', uuidv7()::text FROM t RETURNING id`)
}

func memoriaCacoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO caco_memorias (tenant_id, tipo, texto)
		SELECT id, 'fato', 'memória B' FROM t RETURNING id`)
}

func grupoClientesDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO grupos_clientes (tenant_id, nome) SELECT id, 'grupo B' FROM t RETURNING id`)
}
