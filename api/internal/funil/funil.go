// Package funil é dono das etapas do funil de vendas e do estado de cada contato nele (spec 036).
package funil

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool ou a transação: quem publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// EventoEtapaMudou é publicado a cada troca de etapa (spec 036, item 31): só ids.
var EventoEtapaMudou = eventos.Declarar("contato.etapa_mudou.v1")

// O webhook de saída (spec 017) recebe a troca de etapa na transação de quem moveu (item 31).
func init() {
	eventos.AssinarNaTransacao(EventoEtapaMudou, "webhook", webhook.Assinante(webhook.ContatoEtapaMudou))
}

var (
	// ErrContatoNaoEncontrado vira 404: inexistente, de outro escritório ou fora do funil.
	ErrContatoNaoEncontrado = errors.New("contato não encontrado no funil")
	// ErrEtapaMudou vira 409: a etapa de origem já não é a atual (item 11).
	ErrEtapaMudou = errors.New("contato já mudou de etapa")
	// ErrEtapaInvalida vira 422: etapa que não é do escritório ou está desligada (cenário 36).
	ErrEtapaInvalida = errors.New("etapa inválida")
)

// Etapa é o schema EtapaFunil do contrato.
type Etapa struct {
	ID        string  `json:"id"`
	Chave     string  `json:"chave"`
	Rotulo    string  `json:"rotulo"`
	Descricao string  `json:"descricao"`
	Ordem     int32   `json:"ordem"`
	Ativa     bool    `json:"ativa"`
	Propria   bool    `json:"propria"`
	Nome      string  `json:"nome"` // mesmo valor de rotulo (contrato da tela de etapas)
	Cor       *string `json:"cor,omitempty"`
	Fixa      bool    `json:"fixa"`
}

// Etapas lista as etapas do escritório na ordem configurada; o escritório sem nenhuma ganha as de fábrica (item 2).
func Etapas(ctx context.Context, b Banco, tenant pgtype.UUID) ([]Etapa, error) {
	q := db.New(b)
	if err := q.SemearEtapas(ctx, tenant); err != nil {
		return nil, fmt.Errorf("semear etapas: %w", err)
	}
	linhas, err := q.ListarEtapas(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar etapas: %w", err)
	}
	out := make([]Etapa, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, etapaDe(l))
	}
	return out, nil
}

func etapaDe(l db.ListarEtapasRow) Etapa {
	e := Etapa{l.ID.String(), l.Chave, l.Rotulo, l.Descricao, l.Ordem, l.Ativa, l.Propria, l.Rotulo, nil, l.Fixa}
	if l.Cor.Valid {
		e.Cor = &l.Cor.String
	}
	return e
}

// Situacao é onde o contato está no funil, para outro módulo ler sem tocar em contatos_funil (037).
type Situacao struct {
	Lead       bool
	EtapaID    pgtype.UUID
	EtapaDesde time.Time
}

// SituacaoDosContatos devolve a situação dos contatos pedidos que já têm decisão no funil; o ausente é pendente.
func SituacaoDosContatos(ctx context.Context, b Banco, tenant pgtype.UUID, contatos []pgtype.UUID) (map[pgtype.UUID]Situacao, error) {
	linhas, err := db.New(b).SituacaoDosContatos(ctx, db.SituacaoDosContatosParams{TenantID: tenant, ContatoIds: contatos})
	if err != nil {
		return nil, fmt.Errorf("situação dos contatos no funil: %w", err)
	}
	out := make(map[pgtype.UUID]Situacao, len(linhas))
	for _, l := range linhas {
		out[l.ContatoID] = Situacao{Lead: l.Triagem == "lead", EtapaID: l.EtapaID, EtapaDesde: l.EtapaDesde.Time}
	}
	return out, nil
}
