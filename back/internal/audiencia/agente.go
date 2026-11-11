package audiencia

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Ferramentas do agente de atendimento (spec 033, decisão 10): só a próxima audiência do cliente da conversa.
var (
	// ErrSemCliente: a conversa não chega a um cliente por clientes_contatos (ou não existe neste escritório).
	ErrSemCliente = errors.New("conversa sem cliente ligado")
	// ErrSemAudiencia: o cliente não tem audiência agendada de agora em diante.
	ErrSemAudiencia = errors.New("cliente sem audiência futura")
	// ErrItemNaoPermitido: o agente só marca "Cliente ciente" e "Data e horário confirmados".
	ErrItemNaoPermitido = errors.New("item do barema fora do que o agente marca")
)

// ItensDoAgente são os únicos itens do barema que o agente marca.
var ItensDoAgente = map[string]bool{ItemClienteCiente: true, ItemDataConfirmada: true}

// ProximaAoCliente é o que o cliente pode saber: nada de acordo, resultado, testemunhas, equipe ou notas.
type ProximaAoCliente struct {
	id       pgtype.UUID
	Tipo     string    `json:"tipo"`
	DataHora time.Time `json:"dataHora"`
	Local    string    `json:"local,omitempty"`
	Link     string    `json:"link,omitempty"`
}

// ProximaDaConversa lê a próxima audiência agendada do cliente ligado ao contato da conversa.
func ProximaDaConversa(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) (ProximaAoCliente, error) {
	r, err := db.New(b).ProximaDaConversa(ctx, db.ProximaDaConversaParams{TenantID: tenant, ConversaID: conversa})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ProximaAoCliente{}, ErrSemCliente
	case err != nil:
		return ProximaAoCliente{}, fmt.Errorf("ler próxima audiência da conversa: %w", err)
	case !r.ClienteID.Valid:
		return ProximaAoCliente{}, ErrSemCliente
	case !r.ID.Valid:
		return ProximaAoCliente{}, ErrSemAudiencia
	}
	return ProximaAoCliente{id: r.ID, Tipo: r.Tipo, DataHora: r.DataHora.Time, Local: r.Local.String, Link: r.Link.String}, nil
}

// MarcarPeloCliente conclui o item permitido da próxima audiência; mudou é false quando já estava concluído.
// O evento audiencia.item_barema_concluido.v1 sai só quando muda (cenário 32).
func MarcarPeloCliente(ctx context.Context, b Transacional, tenant, conversa pgtype.UUID, rotulo string) (mudou bool, err error) {
	if !ItensDoAgente[rotulo] {
		return false, ErrItemNaoPermitido
	}
	p, err := ProximaDaConversa(ctx, b, tenant, conversa)
	if err != nil {
		return false, err
	}
	var r db.ConcluirItemPeloRotuloRow
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		r, err = db.New(tx).ConcluirItemPeloRotulo(ctx, db.ConcluirItemPeloRotuloParams{TenantID: tenant, AudienciaID: p.id, Rotulo: rotulo})
		if err != nil || r.Categoria == "" {
			return err
		}
		// o mesmo item volta a ser concluído depois de desmarcado: a chave leva o instante
		chave := p.id.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano)
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: EventoItemConcluido, Chave: chave, Dados: eventos.Dados{"audienciaId": p.id.String()}})
	})
	if err != nil {
		return false, fmt.Errorf("concluir item pelo agente: %w", err)
	}
	if r.Achados == 0 {
		return false, ErrItemNaoEncontrado
	}
	if r.Categoria == "" {
		return false, nil
	}
	slog.InfoContext(ctx, string(EventoItemConcluido), "tenant_id", tenant.String(), "audiencia_id", p.id.String(),
		"categoria", r.Categoria, "origem", "agente")
	return true, nil
}
