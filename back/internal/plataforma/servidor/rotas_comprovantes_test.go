package servidor

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/financeiro"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// imagensDoGate nunca chega ao disco: o gate só alcança a imagem do próprio escritório.
type imagensDoGate struct{}

func (imagensDoGate) ServirDaMensagem(w http.ResponseWriter, _ *http.Request, _, _ pgtype.UUID) {
	sessao.Problema(w, http.StatusNotFound, "midia nao encontrada")
}

// comprovanteSQL cria tenant, contato, conversa, mensagem e um comprovante novo do escritório B (spec 038-D).
const comprovanteSQL = `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
	c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5500000000002', 'B' FROM t RETURNING tenant_id, id),
	cv AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT tenant_id, id, 'whatsapp', now() FROM c RETURNING tenant_id, id),
	m AS (INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		SELECT tenant_id, id, 'whatsapp', 'wamid.gate', 'entrada', 'image', '{}', 'recebida', now() FROM cv RETURNING tenant_id, id),
	k AS (INSERT INTO comprovantes (tenant_id, contato_id, mensagem_id, valor_centavos, confianca)
		SELECT m.tenant_id, c.id, m.id, 1000, 'alta' FROM m, c RETURNING id)
	SELECT id FROM k`

func comprovanteDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, comprovanteSQL)
}

// Comprovantes a confirmar (spec 038-D), como o back/cmd/nm/rotas_comprovantes.go; o comprovante do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return financeiro.RotasComprovantes(b.usuarios.Validador(), b.pool, imagensDoGate{})
	})
	fabricas["/v1/comprovantes/{id}/imagem"] = comprovanteDoB
	fabricas["/v1/comprovantes/{id}/confirmar"] = comprovanteDoB
	fabricas["/v1/comprovantes/{id}/descartar"] = comprovanteDoB
}
