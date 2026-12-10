package funil

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
)

// corpoMaxPlaybook é o corpo-max do PUT /v1/playbooks/{etapaId} (as dicas passam de 4096).
const corpoMaxPlaybook = 16384

// ErrSemPlaybook vira 404: o contato não é lead ou a etapa dele não tem playbook.
var ErrSemPlaybook = errors.New("sem playbook")

// Playbook é o roteiro da etapa: o que o comercial e o agente buscam nela e o que não podem falar.
type Playbook struct {
	EtapaID          pgtype.UUID `json:"etapaId"`
	EtapaNome        string      `json:"etapaNome"`
	Objetivo         string      `json:"objetivo"`
	Dicas            string      `json:"dicas"`
	TopicosProibidos []string    `json:"topicosProibidos"`
	AtualizadoEm     *time.Time  `json:"atualizadoEm,omitempty"`
}

// DadosPlaybook é o corpo do PUT.
type DadosPlaybook struct {
	Objetivo         string   `json:"objetivo"`
	Dicas            string   `json:"dicas"`
	TopicosProibidos []string `json:"topicosProibidos"`
}

func (d DadosPlaybook) valido() bool {
	if utf8.RuneCountInString(d.Objetivo) > 1000 || utf8.RuneCountInString(d.Dicas) > 8000 || len(d.TopicosProibidos) > 50 {
		return false
	}
	for _, t := range d.TopicosProibidos {
		if n := utf8.RuneCountInString(strings.TrimSpace(t)); n == 0 || n > 200 {
			return false
		}
	}
	return true
}

func quando(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

// ListarPlaybooks devolve um por etapa ativa, na ordem; etapa sem playbook vem vazia.
func ListarPlaybooks(ctx context.Context, b Banco, tenant pgtype.UUID) ([]Playbook, error) {
	ls, err := db.New(b).ListarPlaybooks(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar playbooks: %w", err)
	}
	out := make([]Playbook, len(ls))
	for i, l := range ls {
		out[i] = Playbook{l.EtapaID, l.Rotulo, l.Objetivo, l.Dicas, l.TopicosProibidos, quando(l.AtualizadoEm)}
	}
	return out, nil
}

// SalvarPlaybook cria ou substitui o playbook da etapa do tenant.
func SalvarPlaybook(ctx context.Context, b Banco, tenant, etapa pgtype.UUID, d DadosPlaybook) (Playbook, error) {
	if !d.valido() {
		return Playbook{}, ErrAjusteInvalido
	}
	if d.TopicosProibidos == nil {
		d.TopicosProibidos = []string{}
	}
	l, err := db.New(b).SalvarPlaybook(ctx, db.SalvarPlaybookParams{
		Objetivo: d.Objetivo, Dicas: d.Dicas, TopicosProibidos: d.TopicosProibidos, TenantID: tenant, EtapaID: etapa,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Playbook{}, ErrEtapaNaoEncontrada
	}
	if err != nil {
		return Playbook{}, fmt.Errorf("salvar playbook: %w", err)
	}
	return Playbook{etapa, l.Rotulo, d.Objetivo, d.Dicas, d.TopicosProibidos, quando(l.AtualizadoEm)}, nil
}

// PlaybookDoContato é o da etapa em que o contato está; o agente de atendimento o recebe a cada turno.
func PlaybookDoContato(ctx context.Context, b Banco, tenant, contato pgtype.UUID) (Playbook, error) {
	l, err := db.New(b).PlaybookDoContato(ctx, db.PlaybookDoContatoParams{TenantID: tenant, ContatoID: contato})
	if errors.Is(err, pgx.ErrNoRows) {
		return Playbook{}, ErrSemPlaybook
	}
	if err != nil {
		return Playbook{}, fmt.Errorf("playbook do contato: %w", err)
	}
	return Playbook{l.EtapaID, l.Rotulo, l.Objetivo, l.Dicas, l.TopicosProibidos, quando(l.AtualizadoEm)}, nil
}
