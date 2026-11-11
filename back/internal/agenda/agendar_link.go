package agenda

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// ErrSemEndereco vira 409: sem endereço configurado o link não sai (cenário "primeira execução").
var ErrSemEndereco = errors.New("sem_endereco")

// LinkGerado é o link novo; o token só existe nesta resposta (no banco fica o sha256).
type LinkGerado struct {
	URL      string
	ExpiraEm time.Time
}

// LigarAgendamento dá ao módulo a origem pública dos links e a fila da confirmação (montada depois do módulo).
func (m *Modulo) LigarAgendamento(urlPublica string, fila *river.Client[pgx.Tx]) {
	m.urlPublica, m.fila = urlPublica, fila
}

// GerarLink cria o link de uso único do contato (vale 3 dias, regra 1); criadoPor é "ia" ou "usuario".
// conversa é opcional: com ela, a reserva escreve a nota interna e confirma ao cliente ali.
func (m *Modulo) GerarLink(ctx context.Context, tenant, contato, conversa pgtype.UUID, criadoPor string) (LinkGerado, error) {
	bruto := make([]byte, 32)
	if _, err := rand.Read(bruto); err != nil {
		return LinkGerado{}, fmt.Errorf("sortear token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(bruto)
	hash := sha256.Sum256([]byte(token))
	var l db.LinksAgendamento
	err := pgx.BeginTxFunc(ctx, m.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var err error
		l, err = db.New(tx).CriarLinkAgendamento(ctx, db.CriarLinkAgendamentoParams{
			TenantID: tenant, TokenHash: hash[:], ContatoID: contato, ConversaID: conversa, CriadoPor: criadoPor,
		})
		if err != nil {
			return err
		}
		// O endereço é conferido depois do insert: contato de outro escritório responde 404 antes do 409.
		if c, err := lerConfig(ctx, db.New(tx), tenant); err != nil || c.Endereco == "" {
			return cmp.Or(err, ErrSemEndereco)
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: EventoLinkGerado, Chave: l.ID.String(),
			Dados: eventos.Dados{"linkId": l.ID.String(), "contatoId": contato.String()}})
	})
	// Contato de outro escritório (FK) ou conversa de outro escritório ou contato (sem linha): 404, nunca 403.
	if e, ok := errors.AsType[*pgconn.PgError](err); (ok && e.Code == "23503") || errors.Is(err, pgx.ErrNoRows) {
		return LinkGerado{}, ErrNaoEncontrada
	}
	if errors.Is(err, ErrSemEndereco) {
		return LinkGerado{}, err
	}
	if err != nil {
		return LinkGerado{}, fmt.Errorf("criar link de agendamento: %w", err)
	}
	return LinkGerado{URL: m.urlPublica + "/agendar/" + token, ExpiraEm: l.ExpiraEm.Time}, nil
}
