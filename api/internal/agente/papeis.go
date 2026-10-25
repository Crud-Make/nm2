package agente

import (
	"context"
	_ "embed" // instruções prontas do nicho vêm no binário
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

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

// ErrPapelInvalido é o papel fora de atendimento e operador.
var ErrPapelInvalido = errors.New("papel inválido")

// InstrucoesPlataforma são as regras comuns a todo escritório; o turno as põe antes das instruções do papel.
//
//go:embed instrucoes/plataforma.md
var InstrucoesPlataforma string

// O nicho mora aqui, e não em nicho/ na raiz, porque o go:embed não lê fora do módulo api/.
var (
	//go:embed instrucoes/advocacia_atendimento.md
	instrucoesAtendimento string
	//go:embed instrucoes/advocacia_operador.md
	instrucoesOperador string
	//go:embed instrucoes/advocacia_palavras.txt
	palavrasAdvocacia string
)

// Agente é o estado de um papel no escritório.
type Agente struct {
	Papel           string
	Ligado          bool
	VersaoPublicada int32
}

// GarantirPapeis cria os dois papéis desligados com a versão 1 publicada; repetir não muda nada (cenário 26).
func GarantirPapeis(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID) error {
	type pronto struct {
		Papel      string   `json:"papel"`
		Instrucoes string   `json:"instrucoes"`
		Palavras   []string `json:"palavras,omitempty"`
	}
	papeis, err := json.Marshal([]pronto{
		{Papel: PapelAtendimento, Instrucoes: instrucoesAtendimento, Palavras: palavrasIniciais()},
		{Papel: PapelOperador, Instrucoes: instrucoesOperador},
	})
	if err != nil {
		return fmt.Errorf("montar papéis prontos: %w", err)
	}
	if _, err := db.New(tx).GarantirPapeis(ctx, db.GarantirPapeisParams{TenantID: tenant, Papeis: papeis}); err != nil {
		return fmt.Errorf("garantir papéis: %w", err)
	}
	return nil
}

func palavrasIniciais() []string {
	var ps []string
	for l := range strings.Lines(palavrasAdvocacia) {
		if l = strings.TrimSpace(l); l != "" {
			ps = append(ps, l)
		}
	}
	return ps
}

// Listar devolve os dois papéis do escritório, criando-os se ainda não existem.
func Listar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID) ([]Agente, error) {
	if err := GarantirPapeis(ctx, tx, tenant); err != nil {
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

// Ligar liga ou desliga o papel; vale no próximo turno e não apaga versão (cenário 33).
func Ligar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, papel string, ligado bool) (Agente, error) {
	if papel != PapelAtendimento && papel != PapelOperador {
		return Agente{}, ErrPapelInvalido
	}
	as, err := Listar(ctx, tx, tenant)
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
