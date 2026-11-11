package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// EnvioAutomacao é a mensagem de uma regra de automação (spec 018): texto na janela, template aprovado fora dela.
// Quem chama já conferiu as guardas, a janela e o template; a Chave faz a repetição do job não mandar duas vezes.
type EnvioAutomacao struct {
	TenantID, ConversaID, Chave pgtype.UUID
	Texto                       string
	Template                    *PedidoTemplate
}

// EnviarDaAutomacao manda sem atendente, como o sistema (autor ia: a coluna autor não tem "automação").
// A mensagem recusada pela Meta volta com Status falhou e ErroCodigo; erro devolvido é do banco.
func (m *Modulo) EnviarDaAutomacao(ctx context.Context, e EnvioAutomacao) (Item, error) {
	p := Pedido{TenantID: e.TenantID, ConversaID: e.ConversaID, Chave: e.Chave, DoSistema: true, DaAutomacao: true, Texto: e.Texto, Template: e.Template}
	if e.Template != nil {
		p.Texto = preencher(e.Template.Modelo.Texto, e.Template.Valores)
	}
	return m.Enviar(ctx, p)
}

// Modelo traz o template do escritório pelo espelho da Meta; de outro escritório dá ErrModeloNaoEncontrado.
func (m *Modulo) Modelo(ctx context.Context, tenantID, id pgtype.UUID) (Modelo, error) {
	return m.modelos.Modelo(ctx, tenantID, id)
}

// PassarAoHumano tira a conversa da IA com o motivo, abre o aviso da Central e avisa os webhooks, na transação de quem chama.
// Conversa já aguardando ou com atendente fica como está (passou=false).
func PassarAoHumano(ctx context.Context, tx pgx.Tx, tenantID, conversaID pgtype.UUID, motivo string) (passou bool, err error) {
	q := db.New(tx)
	ids, err := q.PassarAoHumano(ctx, db.PassarAoHumanoParams{Motivo: pgtype.Text{String: motivo, Valid: true}, TenantID: tenantID, ID: conversaID})
	if err != nil {
		return false, fmt.Errorf("passar ao humano: %w", err)
	}
	if len(ids) == 0 {
		return false, nil
	}
	if err := abrirAguardando(ctx, tx, tenantID, motivo, ids); err != nil {
		return false, err
	}
	return true, avisarConversa(ctx, q, tenantID, conversaID, AvisoMensagemAtualizada)
}
