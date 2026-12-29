package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	// ErrPropostaFechada vira 409: a proposta foi recusada, expirou ou já tem outra decisão.
	ErrPropostaFechada = errors.New("proposta do agente fechada")
	// ErrCacoSuspenso vira 409: a administração suspendeu o Caco no tenant (spec 092).
	ErrCacoSuspenso = errors.New("caco suspenso")
	// ErrFaltaDado vira 422: ainda falta o que o cartão pede.
	ErrFaltaDado = errors.New("falta dado para criar a tarefa")
)

// Responsavel é a pessoa do cartão (schema Responsavel do contrato).
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Cartoes são as propostas do Caco que a pessoa vê, aceita ou recusa (spec 057).
type Cartoes struct {
	pool    *pgxpool.Pool
	agentes Agentes
	pessoas Pessoas
}

// NovosCartoes recebe do cmd/nm o pool, os agentes que executam a ação aceita e as portas do usuario.
func NovosCartoes(pool *pgxpool.Pool, agentes Agentes, pessoas Pessoas) Cartoes {
	return Cartoes{pool: pool, agentes: agentes, pessoas: pessoas}
}

// VerProposta devolve a proposta só a quem pediu; outro usuário ou escritório recebe ErrNaoEncontrada (404).
func (n Cartoes) VerProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (PropostaInterna, error) {
	p, err := buscarInterna(ctx, db.New(n.pool), quem, id)
	if err != nil {
		return PropostaInterna{}, err
	}
	return n.paraJSONInterna(ctx, p)
}

func buscarInterna(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.PropostasAgenteInterno, error) {
	p, err := q.BuscarPropostaInterna(ctx, db.BuscarPropostaInternaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.PropostasAgenteInterno{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.PropostasAgenteInterno{}, fmt.Errorf("buscar proposta do agente interno: %w", err)
	}
	return p, nil
}

// PropostaInterna é o schema PropostaAgenteInterno do contrato.
type PropostaInterna struct {
	ID         string             `json:"id"`
	Tipo       string             `json:"tipo"`
	Resumo     string             `json:"resumo"`
	Status     string             `json:"status"`
	Rascunho   RascunhoDaProposta `json:"rascunho"`
	Faltando   []string           `json:"faltando"`
	TarefaID   string             `json:"tarefaId,omitempty"`
	CriadaEm   time.Time          `json:"criadaEm"`
	DecididaEm *time.Time         `json:"decididaEm,omitempty"`
}

// RascunhoDaProposta é o rascunho como o cartão mostra.
type RascunhoDaProposta struct {
	Descricao    string       `json:"descricao,omitempty"`
	Responsavel  *Responsavel `json:"responsavel,omitempty"`
	Prazo        *time.Time   `json:"prazo,omitempty"`
	PrazoComHora bool         `json:"prazoComHora,omitempty"`
	Prioridade   string       `json:"prioridade,omitempty"`
	ListaID      string       `json:"listaId,omitempty"`
}

// paraJSONInterna monta a proposta do contrato com o nome do responsável.
func (n Cartoes) paraJSONInterna(ctx context.Context, p db.PropostasAgenteInterno) (PropostaInterna, error) {
	out := PropostaInterna{ID: p.ID.String(), Tipo: p.Tipo, Resumo: p.Resumo, Status: p.Status, Faltando: p.Faltando,
		CriadaEm: p.CriadaEm.Time}
	if out.Faltando == nil {
		out.Faltando = []string{}
	}
	if p.DecididaEm.Valid {
		out.DecididaEm = &p.DecididaEm.Time
	}
	if p.Tipo != tipoTarefa { // os Dados da ação não vão para a tela: o cartão mostra o resumo
		return out, nil
	}
	var r rascunho
	if err := json.Unmarshal(p.Rascunho, &r); err != nil {
		return PropostaInterna{}, fmt.Errorf("ler rascunho: %w", err)
	}
	out.Rascunho = RascunhoDaProposta{Descricao: r.Descricao, Prazo: r.Prazo, PrazoComHora: r.PrazoComHora,
		Prioridade: r.Prioridade, ListaID: r.ListaID}
	if p.TarefaID.Valid {
		out.TarefaID = p.TarefaID.String()
	}
	var resp pgtype.UUID
	if r.ResponsavelID != "" && resp.Scan(r.ResponsavelID) == nil {
		nomes, err := n.pessoas.Donos.Nomes(ctx, p.TenantID, []pgtype.UUID{resp})
		if err != nil {
			return PropostaInterna{}, fmt.Errorf("nome do responsável: %w", err)
		}
		out.Rascunho.Responsavel = &Responsavel{ID: r.ResponsavelID, Nome: nomes[resp]}
	}
	return out, nil
}
