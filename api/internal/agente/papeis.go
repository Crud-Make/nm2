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

// Agente é o papel como a tela Agente o mostra (contrato, schema Agente).
type Agente struct {
	Papel            string
	Ligado           bool
	Publicada        Versao
	Rascunho         *Versao // nil quando não há
	PalavrasDoNicho  []string
	BloqueioPublicar string // primeiro motivo que impede publicar; "" quando pode
}

// GarantirPapeis cria os dois papéis desligados com a versão 1 publicada; repetir não muda nada (cenário 26).
// A versão guarda só as palavras do escritório: as do nicho vêm do Nicho na leitura (cenário 32).
func GarantirPapeis(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, n Nicho) error {
	type pronto struct {
		Papel      string `json:"papel"`
		Instrucoes string `json:"instrucoes"`
	}
	papeis, err := json.Marshal([]pronto{
		{Papel: PapelAtendimento, Instrucoes: n.Atendimento},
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

// Ligar liga ou desliga o papel; vale no próximo turno e não apaga versão (cenário 33). Sem chave da IA só desliga.
func (m *Modulo) Ligar(ctx context.Context, tenant pgtype.UUID, papel string, ligado bool) (Agente, error) {
	if err := conferirPapel(papel); err != nil {
		return Agente{}, err
	}
	if ligado && !m.temChaveIA(ctx) {
		return Agente{}, ErrSemChaveIA
	}
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		l, err := db.New(tx).MudarLigado(ctx, db.MudarLigadoParams{TenantID: tenant, Papel: papel, Ligado: ligado})
		if err != nil {
			return fmt.Errorf("mudar ligado: %w", err)
		}
		if l.Mudou {
			evento := EventoDesligado
			if ligado {
				evento = EventoLigado
			}
			slog.InfoContext(ctx, evento, "tenant_id", tenant.String(), "papel", papel)
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, papel)
}

func conferirPapel(papel string) error {
	if papel != PapelAtendimento && papel != PapelOperador {
		return ErrPapelInvalido
	}
	return nil
}
