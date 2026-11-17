package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Cartão do agente da equipe (spec 057, decisão 020): o gate não chega aos agentes de domínio nem ao modelo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		pessoas := orquestrador.Pessoas{Identidade: b.usuarios.Identidade, Donos: tarefa.Donos{Nomes: b.usuarios.Nomes}}
		return orquestrador.NovoInterno(b.pool, nil, orquestrador.Teto{}, orquestrador.Agentes{}, pessoas).Rotas(b.usuarios.Validador())
	})
	for _, c := range []string{"/v1/agente-interno/propostas/{id}", "/v1/agente-interno/propostas/{id}/aceitar",
		"/v1/agente-interno/propostas/{id}/recusar"} {
		fabricas[c] = propostaInternaDoB
	}
}

// propostaInternaDoB cria, no escritório B, uma proposta aberta do agente da equipe (spec 057, teste que prova).
func propostaInternaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.br', 'B', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		p AS (INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id)
			SELECT tenant_id, id, uuidv7(), uuidv7() FROM u RETURNING tenant_id, id, usuario_id, conversa_id)
		INSERT INTO propostas_agente_interno (tenant_id, pedido_id, usuario_id, conversa_id, rascunho, faltando)
		SELECT tenant_id, id, usuario_id, conversa_id, '{"descricao": "tarefa B"}', '{responsavel}' FROM p RETURNING id`)
}
