package bi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/bi/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// EventoContatoRegistrado é o evento do x-agente de POST /v1/bi/pos-venda/contatos.
var EventoContatoRegistrado = eventos.Declarar("pos_venda.contato_registrado.v1")

var (
	// ErrContatoInvalido é motivo, canal ou ocasião fora do permitido: vira 422.
	ErrContatoInvalido = errors.New("bi: contato de pós-venda inválido")
	// ErrJaRegistrado é a mesma ocasião do mesmo cliente de novo: vira 409 (item 19).
	ErrJaRegistrado = errors.New("bi: contato já registrado nesta ocasião")
	// ErrClienteNaoEncontrado é a pasta inexistente ou de outro escritório: vira 404.
	ErrClienteNaoEncontrado = errors.New("bi: cliente não encontrado")
)

var (
	motivosPosVenda = map[string]bool{"aniversario": true, "beneficio": true, "marco": true, "outro": true}
	canaisPosVenda  = map[string]bool{"whatsapp": true, "ligacao": true, "presencial": true, "outro": true}
)

// NovoContato é o corpo do registro; canal vazio é WhatsApp.
type NovoContato struct {
	ClienteID  pgtype.UUID `json:"clienteId"`
	Motivo     string      `json:"motivo"`
	Ocasiao    string      `json:"ocasiao"`
	Canal      string      `json:"canal"`
	Observacao *string     `json:"observacao"`
}

// ContatoRegistrado é a resposta do 201.
type ContatoRegistrado struct {
	ID           string    `json:"id"`
	RegistradoEm time.Time `json:"registradoEm"`
}

// RegistrarContato grava que o cliente foi contatado; contato registrado não muda (item 19).
func (m *Modulo) RegistrarContato(ctx context.Context, tenant, usuario pgtype.UUID, n NovoContato) (ContatoRegistrado, error) {
	if n.Canal == "" {
		n.Canal = "whatsapp"
	}
	n.Ocasiao = strings.TrimSpace(n.Ocasiao)
	if !n.ClienteID.Valid || !motivosPosVenda[n.Motivo] || !canaisPosVenda[n.Canal] || n.Ocasiao == "" || len(n.Ocasiao) > 120 {
		return ContatoRegistrado{}, ErrContatoInvalido
	}
	obs := pgtype.Text{}
	if n.Observacao != nil && strings.TrimSpace(*n.Observacao) != "" {
		obs = pgtype.Text{String: strings.TrimSpace(*n.Observacao), Valid: true}
	}
	var r db.RegistrarContatoPosVendaRow
	err := eventos.EmTransacao(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		r, err = db.New(tx).RegistrarContatoPosVenda(ctx, db.RegistrarContatoPosVendaParams{
			TenantID: tenant, ClienteID: n.ClienteID, Motivo: n.Motivo, Ocasiao: n.Ocasiao, Canal: n.Canal,
			Observacao: obs, RegistradoPor: usuario,
		})
		if err != nil {
			return err
		}
		// Sem dado pessoal: só ids e enums.
		dados := eventos.Dados{"contatoPosVendaId": r.ID.String(), "clienteId": n.ClienteID.String(), "motivo": n.Motivo, "canal": n.Canal}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: EventoContatoRegistrado, Chave: r.ID.String(), Dados: dados})
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			return ContatoRegistrado{}, ErrJaRegistrado
		case "23503":
			return ContatoRegistrado{}, ErrClienteNaoEncontrado
		}
	}
	if err != nil {
		return ContatoRegistrado{}, fmt.Errorf("registrar contato do pós-venda: %w", err)
	}
	// Sem dado pessoal: só ids e o motivo.
	slog.InfoContext(ctx, string(EventoContatoRegistrado), "tenant_id", tenant.String(), "contato_id", r.ID.String(), "motivo", n.Motivo, "canal", n.Canal)
	return ContatoRegistrado{ID: r.ID.String(), RegistradoEm: r.RegistradoEm.Time}, nil
}
