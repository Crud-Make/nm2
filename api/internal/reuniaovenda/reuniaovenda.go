// Package reuniaovenda guarda a reunião de venda do contato: transcrição, análise da IA e tarefas sugeridas.
package reuniaovenda

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Erros que viram 404, 409 e 422.
var (
	ErrNaoEncontrada = errors.New("reuniaovenda: não encontrada")
	ErrConflito      = errors.New("reuniaovenda: estado não permite")
	ErrInvalido      = errors.New("reuniaovenda: pedido inválido")
	ErrIndisponivel  = errors.New("reuniaovenda: análise indisponível")
)

const transcricaoMaxima = 204800

// Banco é o pool do Postgres.
type Banco = *pgxpool.Pool

// Sugestao é uma tarefa sugerida pela análise.
type Sugestao struct {
	Titulo   string       `json:"titulo"`
	Prazo    *string      `json:"prazo,omitempty"`
	Aceita   bool         `json:"aceita"`
	TarefaID *pgtype.UUID `json:"tarefaId,omitempty"`
}

// Analise é o schema AnaliseReuniaoVenda.
type Analise struct {
	Resumo           string     `json:"resumo"`
	PontosFortes     []string   `json:"pontosFortes"`
	Objecoes         []string   `json:"objecoes"`
	ProximosPassos   []string   `json:"proximosPassos"`
	TarefasSugeridas []Sugestao `json:"tarefasSugeridas"`
	Qualificacao     *Bant      `json:"qualificacao,omitempty"`
}

// Bant é a qualificação do NM ONE (SalesAnalysisResult); vazio = não foi dito. Mesmo formato do parecer da ligação.
type Bant struct {
	Orcamento   string `json:"orcamento,omitempty"`
	Decisor     string `json:"decisor,omitempty"`
	Necessidade string `json:"necessidade,omitempty"`
	Prazo       string `json:"prazo,omitempty"`
}

// Reuniao é o schema ReuniaoVenda.
type Reuniao struct {
	ID          pgtype.UUID `json:"id"`
	ContatoID   pgtype.UUID `json:"contatoId"`
	Titulo      string      `json:"titulo"`
	Inicio      *time.Time  `json:"inicio,omitempty"`
	Link        *string     `json:"linkReuniao,omitempty"`
	Transcricao *string     `json:"transcricao,omitempty"`
	Analise     *Analise    `json:"analise,omitempty"`
	AnalisadaEm *time.Time  `json:"analisadaEm,omitempty"`
	CriadoEm    time.Time   `json:"criadoEm"`
}

// shortcut: SQL direto no pgx (sem sqlc, que não está na máquina); passa para queries.sql quando o sqlc rodar.
const colunas = `id, contato_id, titulo, inicio, link_reuniao, transcricao, analise, analisada_em, criado_em`

type linha interface{ Scan(dest ...any) error }

func ler(l linha) (Reuniao, error) {
	var r Reuniao
	err := l.Scan(&r.ID, &r.ContatoID, &r.Titulo, &r.Inicio, &r.Link, &r.Transcricao, &r.Analise, &r.AnalisadaEm, &r.CriadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNaoEncontrada
	}
	return r, err
}

func buscar(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, tenant, id pgtype.UUID, trava string) (Reuniao, error) {
	return ler(q.QueryRow(ctx, `SELECT `+colunas+` FROM reunioes_venda WHERE tenant_id = $1 AND id = $2 `+trava, tenant, id))
}
