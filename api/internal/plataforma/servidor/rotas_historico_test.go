package servidor

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Consulta estruturada do Caco (spec 094): fotografias, registros, permissões, reconciliação e a chave liga/desliga.
// Fontes vazias: o gate só confere sessão, papel e limite antes de qualquer leitura.
func init() {
	for _, c := range []string{"", "/decisao", "/permissoes", "/permissoes/eventos", "/revisao", "/reconciliacao"} {
		fabricas["/v1/historico/fotografias/{id}"+c] = fotografiaDoB
	}
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v := b.usuarios.Validador()
		chave := agente.NovaConsultaEstruturada(b.pool, nil)
		h := historico.New(b.pool, b.cifra, t.TempDir(), historico.Fontes{}, chave.Ligada, func(context.Context, sessao.Identidade, historico.Auditoria) {})
		todas := chave.Rotas(v)
		todas = append(todas, h.RotasFotografias(v)...)
		todas = append(todas, h.RotasRegistros(v)...)
		return append(todas, h.RotasPermissoes(v)...)
	})
}

// fotografiaDoB: fotografia validada do escritório B; ver, decidir, permissões, revisão e reconciliação do A dão 404.
func fotografiaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO fotografias_historicas (tenant_id, fonte, entidade, nome_arquivo, md5, sha256, tamanho_bytes, linhas,
			ids_distintos, caminho_original, estado, referencia)
		SELECT id, 'clickup', 'tarefa', 'b.jsonl', repeat('a', 32), repeat('b', 64), 10, 1, 1, 'x', 'validada', true
		FROM t RETURNING id`)
}
