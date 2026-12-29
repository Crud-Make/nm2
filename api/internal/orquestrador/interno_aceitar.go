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

	"github.com/Crud-Make/nm2/api/internal/agente"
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

// Aceite é a resposta do aceitar: a proposta e a tarefa criada, ou o texto da ação executada (spec 063).
type Aceite struct {
	Proposta PropostaInterna `json:"proposta"`
	Tarefa   *tarefa.Tarefa  `json:"tarefa,omitempty"`
	Texto    string          `json:"texto,omitempty"`
}

// aceito é o que a transação do aceite devolve.
type aceito struct {
	p      db.PropostasAgenteInterno
	tarefa *tarefa.Tarefa
	texto  string
}

// AceitarProposta cria a tarefa, na transação do aceite, ou executa a ação, fora dela e com o começo já gravado, com a
// identidade de quem clicou (permissão conferida de novo); repetir devolve o mesmo sem executar de novo.
func (n Cartoes) AceitarProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, c Complemento) (Aceite, error) {
	if suspenso, err := agente.CacoSuspenso(ctx, n.pool, quem.TenantID); err != nil {
		return Aceite{}, err
	} else if suspenso {
		return Aceite{}, ErrCacoSuspenso
	}
	var a aceito
	err := pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		var err error
		a, err = n.aceitarNa(ctx, tx, quem, id, c)
		return err
	})
	if err == nil && a.p.Status == internaAberta { // ação com o começo gravado
		a, err = n.executarComecada(ctx, quem, a.p)
	}
	if err != nil {
		return Aceite{}, err
	}
	out, err := n.paraJSONInterna(ctx, a.p)
	if err != nil {
		return Aceite{}, err
	}
	return Aceite{Proposta: out, Tarefa: a.tarefa, Texto: a.texto}, nil
}

func (n Cartoes) aceitarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, c Complemento) (aceito, error) {
	q := db.New(tx)
	p, err := q.TravarPropostaInterna(ctx, db.TravarPropostaInternaParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return aceito{}, ErrNaoEncontrada
	}
	if err != nil {
		return aceito{}, fmt.Errorf("travar proposta do agente interno: %w", err)
	}
	switch {
	case p.Status == internaAceita && p.Tipo != tipoTarefa:
		return aceito{p: p}, nil
	case p.Status == internaAceita:
		err := tarefa.ConferirVisivel(ctx, tx, quem, p.TarefaID) // pode ter ido para espaço privado ou sido apagada
		if errors.Is(err, tarefa.ErrNaoEncontrada) {
			return aceito{}, ErrNaoEncontrada
		}
		if err != nil {
			return aceito{}, err
		}
		t, err := tarefa.Ver(ctx, tx, quem.TenantID, p.TarefaID)
		return aceito{p: p, tarefa: &t}, err
	case p.Status != internaAberta, time.Since(p.CriadaEm.Time) > validadeProposta: // vencida antes da varredura diária
		return aceito{}, ErrPropostaFechada
	case p.Tipo != tipoTarefa:
		return comecarNa(ctx, tx, p)
	}
	return n.criarTarefaNa(ctx, tx, quem, p, c)
}

func (n Cartoes) criarTarefaNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p db.PropostasAgenteInterno, c Complemento) (aceito, error) {
	t, bruto, err := n.criarDaProposta(ctx, tx, quem, p, c)
	if err != nil {
		return aceito{}, err
	}
	var tarefaID pgtype.UUID
	if err := tarefaID.Scan(t.ID); err != nil {
		return aceito{}, fmt.Errorf("id da tarefa criada: %w", err)
	}
	p, err = db.New(tx).AceitarPropostaInterna(ctx, db.AceitarPropostaInternaParams{TenantID: quem.TenantID, ID: p.ID,
		TarefaID: tarefaID, Rascunho: bruto, UsuarioID: quem.UsuarioID})
	if err != nil {
		return aceito{}, fmt.Errorf("aceitar proposta do agente interno: %w", err)
	}
	return aceito{p: p, tarefa: &t}, publicarDecisaoInterna(ctx, tx, EventoPropostaAceita, p)
}

// criarDaProposta completa o rascunho com o corpo, confere o que falta e cria a tarefa; devolve o rascunho final.
func (n Cartoes) criarDaProposta(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p db.PropostasAgenteInterno, c Complemento) (tarefa.Tarefa, []byte, error) {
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
