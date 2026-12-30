package analise

import (
	"context"
	"strings"
	"testing"
	"time"

	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

type bomDiaPronto struct{ painel.GuardaBomDia }

func (bomDiaPronto) Ler(context.Context, pgtype.UUID, time.Time) (painel.BomDiaGuardado, bool, error) {
	return painel.BomDiaGuardado{Texto: "SITUACOES-DO-DIA"}, true, nil
}

// Spec 117: o que é prioridade no escritório são também as tarefas urgentes, que o Bom dia sozinho não conta.
func TestResponderEquipe_BomDiaTrazAsTarefasPrioritarias(t *testing.T) {
	pool := testebanco.Pool(t)
	quem := sessao.Identidade{Papel: sessao.Admin}
	if err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING tenant_id, id)
		INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, prioridade)
		SELECT tenant_id, 'Responder a notificação', 'pessoa', id, 'urgente' FROM u RETURNING tenant_id, responsavel_id`).
		Scan(&quem.TenantID, &quem.UsuarioID); err != nil {
		t.Fatal(err)
	}
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: LerBomDia.Nome, Entrada: json.RawMessage(`{}`)}), iateste.Texto("ok"))
	usuarios := usuario.New(pool)
	a := New(pool, usuarios.Nomes, nil, &painel.Caco{Guarda: bomDiaPronto{}, Nomes: usuarios.Nomes}, f).
		ComOperacao(&painel.Operador{Banco: pool, Equipe: usuarios.Equipe})
	if _, err := a.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "o que é prioridade?"}}}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	if r := ms[len(ms)-1].Resultados[0]; r.Erro || !strings.Contains(r.Conteudo, "SITUACOES-DO-DIA") || !strings.Contains(r.Conteudo, "Responder a notificação") {
		t.Errorf("bom dia = %+v", r)
	}
}
