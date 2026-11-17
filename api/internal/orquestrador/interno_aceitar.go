package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Complemento é o que a pessoa completou ou corrigiu no cartão; nil fica o do rascunho.
type Complemento struct {
	Descricao     *string    `json:"descricao"`
	ResponsavelID *string    `json:"responsavelId"`
	Prazo         *time.Time `json:"prazo"`
	PrazoComHora  *bool      `json:"prazoComHora"`
}

// Aceite é a resposta do aceitar: a proposta e a tarefa criada.
type Aceite struct {
	Proposta PropostaInterna `json:"proposta"`
	Tarefa   tarefa.Tarefa   `json:"tarefa"`
}

// AceitarProposta cria a tarefa com a identidade de quem clicou (permissão conferida de novo) e marca a proposta
// aceita na mesma transação; repetir devolve a mesma tarefa.
func (n *Interno) AceitarProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, c Complemento) (Aceite, error) {
	var p db.PropostasAgenteInterno
	var t tarefa.Tarefa
	err := pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		var err error
		p, t, err = n.aceitarNa(ctx, tx, quem, id, c)
		return err
	})
	if err != nil {
		return Aceite{}, err
	}
	out, err := n.paraJSONInterna(ctx, p)
	if err != nil {
		return Aceite{}, err
	}
	return Aceite{Proposta: out, Tarefa: t}, nil
}

func (n *Interno) aceitarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, c Complemento) (db.PropostasAgenteInterno, tarefa.Tarefa, error) {
	q := db.New(tx)
	p, err := q.TravarPropostaInterna(ctx, db.TravarPropostaInternaParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return p, tarefa.Tarefa{}, ErrNaoEncontrada
	}
	if err != nil {
		return p, tarefa.Tarefa{}, fmt.Errorf("travar proposta do agente interno: %w", err)
	}
	switch p.Status {
	case internaAceita:
		t, err := tarefa.Ver(ctx, tx, quem.TenantID, p.TarefaID)
		return p, t, err
	case internaAberta:
		if time.Since(p.CriadaEm.Time) > validadeProposta { // vencida antes da varredura diária
			return p, tarefa.Tarefa{}, ErrPropostaFechada
		}
	default:
		return p, tarefa.Tarefa{}, ErrPropostaFechada
	}
	t, bruto, err := n.criarDaProposta(ctx, tx, quem, p, c)
	if err != nil {
		return p, tarefa.Tarefa{}, err
	}
	var tarefaID pgtype.UUID
	if err := tarefaID.Scan(t.ID); err != nil {
		return p, tarefa.Tarefa{}, fmt.Errorf("id da tarefa criada: %w", err)
	}
	p, err = q.AceitarPropostaInterna(ctx, db.AceitarPropostaInternaParams{TenantID: quem.TenantID, ID: id,
		TarefaID: tarefaID, Rascunho: bruto, UsuarioID: quem.UsuarioID})
	if err != nil {
		return p, tarefa.Tarefa{}, fmt.Errorf("aceitar proposta do agente interno: %w", err)
	}
	return p, t, publicarDecisaoInterna(ctx, tx, EventoPropostaAceita, p)
}

// criarDaProposta completa o rascunho com o corpo, confere o que falta e cria a tarefa; devolve o rascunho final.
func (n *Interno) criarDaProposta(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p db.PropostasAgenteInterno, c Complemento) (tarefa.Tarefa, []byte, error) {
	var r rascunho
	if err := json.Unmarshal(p.Rascunho, &r); err != nil {
		return tarefa.Tarefa{}, nil, fmt.Errorf("ler rascunho: %w", err)
	}
	r = completar(r, c)
	nova, err := novaTarefa(r, p.Faltando, p.ID)
	if err != nil {
		return tarefa.Tarefa{}, nil, err
	}
	t, err := tarefa.CriarPelaConversa(ctx, tx, n.pessoas.Donos, quem, nova)
	if err != nil {
		return tarefa.Tarefa{}, nil, err
	}
	bruto, err := json.Marshal(r)
	if err != nil {
		return tarefa.Tarefa{}, nil, fmt.Errorf("rascunho: %w", err)
	}
	return t, bruto, nil
}

// completar junta o que a pessoa mandou com o rascunho.
func completar(r rascunho, c Complemento) rascunho {
	if c.Descricao != nil {
		r.Descricao = *c.Descricao
	}
	if c.ResponsavelID != nil {
		r.ResponsavelID = *c.ResponsavelID
	}
	if c.Prazo != nil {
		r.Prazo = c.Prazo
	}
	if c.PrazoComHora != nil {
		r.PrazoComHora = *c.PrazoComHora
	}
	return r
}

// novaTarefa monta a tarefa do rascunho completo; o que o agente marcou como faltando e segue vazio é ErrFaltaDado.
func novaTarefa(r rascunho, faltando []string, proposta pgtype.UUID) (tarefa.Nova, error) {
	n := tarefa.Nova{Descricao: r.Descricao, Prioridade: r.Prioridade, Chave: proposta.String()}
	if r.ResponsavelID != "" && n.ResponsavelID.Scan(r.ResponsavelID) != nil {
		return n, ErrFaltaDado
	}
	if r.ListaID != "" && n.ListaID.Scan(r.ListaID) != nil {
		return n, ErrFaltaDado
	}
	if r.Prazo != nil {
		n.Prazo = pgtype.Timestamptz{Time: *r.Prazo, Valid: true}
		n.PrazoComHora = pgtype.Bool{Bool: r.PrazoComHora, Valid: true}
	}
	vazio := map[string]bool{"descricao": r.Descricao == "", "responsavel": !n.ResponsavelID.Valid, "prazo": r.Prazo == nil}
	if vazio["descricao"] || slices.ContainsFunc(faltando, func(f string) bool { return vazio[f] }) {
		return n, ErrFaltaDado
	}
	return n, nil
}
