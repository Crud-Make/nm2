package aviso

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// O aviso do limite da IA (spec 023) leva à tela Agente, que a equipe toda vê; sem alvo chegaria "Sem permissão".
func TestDestino_LimiteDaIALevaAoAgente(t *testing.T) {
	if d := destino(AgenteLimite, pgtype.UUID{}, sessao.Admin); d.Rota != "/agente" || d.SemPermissao {
		t.Errorf("destino do limite para o admin = %+v, quero /agente", d)
	}
	if d := destino(AgenteLimite, pgtype.UUID{}, sessao.Atendente); d.Rota != "/agente" || d.SemPermissao {
		t.Errorf("destino do limite para o atendente = %+v, quero /agente", d)
	}
}
