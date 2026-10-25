package agente

import (
	"context"
	_ "embed" // as regras da plataforma vêm no binário
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// Papéis prontos (spec 018, cenário 26).
const (
	PapelAtendimento = "atendimento"
	PapelOperador    = "operador"
)

// Eventos de ligar e desligar um papel (spec 018, API).
const (
	EventoLigado    = "agente.ligado.v1"
	EventoDesligado = "agente.desligado.v1"
)

var (
	// ErrPapelInvalido é o papel fora de atendimento e operador.
	ErrPapelInvalido = errors.New("papel inválido")
	// ErrSemChaveIA é ligar um papel sem ANTHROPIC_API_KEY configurada (decisão 010): vira 409.
	ErrSemChaveIA = errors.New("a chave da IA não está configurada")
)

// InstrucoesPlataforma são as regras comuns a todo escritório; o turno as põe antes das instruções do papel.
//
//go:embed instrucoes/plataforma.md
var InstrucoesPlataforma string

// Nicho são as instruções prontas que o escritório recebe ao nascer (ex.: api/nicho/advocacia).
type Nicho struct {
	Atendimento string
	Operador    string
	Palavras    []string // passam a conversa ao advogado sem modelo; só no Atendimento
}

// Agente é o estado de um papel no escritório.
type Agente struct {
	Papel           string
	Ligado          bool
	VersaoPublicada int32
}

// GarantirPapeis cria os dois papéis desligados com a versão 1 publicada; repetir não muda nada (cenário 26).
func GarantirPapeis(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, n Nicho) error {
	type pronto struct {
		Papel      string   `json:"papel"`
		Instrucoes string   `json:"instrucoes"`
		Palavras   []string `json:"palavras,omitempty"`
	}
	papeis, err := json.Marshal([]pronto{
		{Papel: PapelAtendimento, Instrucoes: n.Atendimento, Palavras: n.Palavras},
		{Papel: PapelOperador, Instrucoes: n.Operador},
	})
	if err != nil {
		return fmt.Errorf("montar papéis prontos: %w", err)
	}
	if _, err := db.New(tx).GarantirPapeis(ctx, db.GarantirPapeisParams{TenantID: tenant, Papeis: papeis}); err != nil {
		return fmt.Errorf("garantir papéis: %w", err)
	}
	return nil
}

// Listar devolve os dois papéis do escritório, criando-os se ainda não existem.
func (m *Modulo) Listar(ctx context.Context, tenant pgtype.UUID) ([]Agente, error) {
	var as []Agente
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		as, err = m.listar(ctx, tx, tenant)
		return err
	})
	return as, err
}

func (m *Modulo) listar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID) ([]Agente, error) {
	if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
		return nil, err
	}
	linhas, err := db.New(tx).ListarPapeis(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar agentes: %w", err)
	}
	as := make([]Agente, 0, len(linhas))
	for _, l := range linhas {
		as = append(as, Agente{Papel: l.Papel, Ligado: l.Ligado, VersaoPublicada: l.VersaoPublicada})
	}
	return as, nil
}

// Ligar liga ou desliga o papel; vale no próximo turno e não apaga versão (cenário 33). Sem chave da IA só desliga.
func (m *Modulo) Ligar(ctx context.Context, tenant pgtype.UUID, papel string, ligado bool) (Agente, error) {
	if papel != PapelAtendimento && papel != PapelOperador {
		return Agente{}, ErrPapelInvalido
	}
	if ligado && !m.temChaveIA {
		return Agente{}, ErrSemChaveIA
	}
	var a Agente
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		a, err = m.ligar(ctx, tx, tenant, papel, ligado)
		return err
	})
	return a, err
}

func (m *Modulo) ligar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, papel string, ligado bool) (Agente, error) {
	as, err := m.listar(ctx, tx, tenant)
	if err != nil {
		return Agente{}, err
	}
	l, err := db.New(tx).MudarLigado(ctx, db.MudarLigadoParams{TenantID: tenant, Papel: papel, Ligado: ligado})
	if err != nil {
		return Agente{}, fmt.Errorf("mudar ligado: %w", err)
	}
	if l.Mudou {
		evento := EventoDesligado
		if ligado {
			evento = EventoLigado
		}
		slog.InfoContext(ctx, evento, "tenant_id", tenant.String(), "papel", papel)
	}
	for _, a := range as {
		if a.Papel == papel {
			a.Ligado = l.Ligado
			return a, nil
		}
	}
	return Agente{}, fmt.Errorf("papel %s sumiu depois de garantido", papel)
}
