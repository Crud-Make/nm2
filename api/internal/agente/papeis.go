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
	// PapelLeitor lê cada movimentação de processo e grava a leitura (spec 026, parte E).
	PapelLeitor = "leitor_movimentacoes"
	// PapelAvisoCliente avisa o cliente da movimentação lida (spec 026, parte F).
	PapelAvisoCliente = "aviso_cliente"
)

// motivoSemLeitor é o 409 de ligar o Aviso com o Leitor desligado (spec 026, cenário 37).
const motivoSemLeitor = "Ligue antes o Leitor de movimentações"

// Eventos de ligar e desligar um papel (spec 018, API).
const (
	EventoLigado    = "agente.ligado.v1"
	EventoDesligado = "agente.desligado.v1"
)

var (
	// ErrPapelInvalido é o papel fora dos quatro prontos.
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
	Atendimento  string
	Operador     string
	Leitor       string
	AvisoCliente string
	Palavras     []string // passam a conversa ao advogado sem modelo; só no Atendimento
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

// GarantirPapeis cria os papéis prontos desligados com a versão 1 publicada; repetir não muda nada (cenário 26).
// A versão guarda só as palavras do escritório: as do nicho vêm do Nicho na leitura (cenário 32).
func GarantirPapeis(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, n Nicho) error {
	type pronto struct {
		Papel      string `json:"papel"`
		Instrucoes string `json:"instrucoes"`
	}
	papeis, err := json.Marshal([]pronto{
		{Papel: PapelAtendimento, Instrucoes: n.Atendimento},
		{Papel: PapelOperador, Instrucoes: n.Operador},
		{Papel: PapelLeitor, Instrucoes: n.Leitor},
		{Papel: PapelAvisoCliente, Instrucoes: n.AvisoCliente},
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
		q := db.New(tx)
		if err := conferirLeitor(ctx, q, tenant, papel, ligado); err != nil {
			return err
		}
		if err := mudarLigado(ctx, q, tenant, papel, ligado); err != nil {
			return err
		}
		if papel == PapelLeitor && !ligado { // o Aviso só avisa o que o Leitor leu (spec 026, cenário 37)
			return mudarLigado(ctx, q, tenant, PapelAvisoCliente, false)
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, papel)
}

func conferirPapel(papel string) error {
	switch papel {
	case PapelAtendimento, PapelOperador, PapelLeitor, PapelAvisoCliente:
		return nil
	}
	return ErrPapelInvalido
}

// mudarLigado grava o ligado e loga o evento quando mudou.
func mudarLigado(ctx context.Context, q *db.Queries, tenant pgtype.UUID, papel string, ligado bool) error {
	id, err := q.IDDoPapel(ctx, db.IDDoPapelParams{TenantID: tenant, Papel: papel})
	if err != nil {
		return fmt.Errorf("ler agente do papel: %w", err)
	}
	l, err := q.MudarLigado(ctx, db.MudarLigadoParams{TenantID: tenant, AgenteID: id, Ligado: ligado})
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
}

// conferirLeitor: o Aviso ao cliente só liga com o Leitor ligado, porque só avisa o que o Leitor leu (cenário 37).
func conferirLeitor(ctx context.Context, q *db.Queries, tenant pgtype.UUID, papel string, ligado bool) error {
	if papel != PapelAvisoCliente || !ligado {
		return nil
	}
	leitor, err := q.LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelLeitor})
	if err != nil {
		return fmt.Errorf("ler papel leitor: %w", err)
	}
	if !leitor.Ligado {
		return &ErroBloqueio{Motivo: motivoSemLeitor}
	}
	return nil
}
