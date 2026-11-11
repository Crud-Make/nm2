package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Alvos de ação de automação que não valem mais para a tarefa (spec 055-E2): a ação fica pulada com o motivo.
var (
	ErrStatusForaDaLista = errors.New("tarefa: o status não vale na lista da tarefa")
	ErrForaDaEquipe      = errors.New("tarefa: pessoa fora da equipe")
	ErrTagForaDoEspaco   = errors.New("tarefa: tag fora do espaço da tarefa")
)

// Modos do definir_responsavel.
const (
	ModoAdicionar  = "adicionar"
	ModoRemover    = "remover"
	ModoSubstituir = "substituir"
)

// As funções abaixo são as ações de automação sobre a tarefa (spec 055-E2). Rodam com a identidade de sistema do
// tenant (admin, sem usuário) pelas mesmas escritas da tela; o contexto marcado por regra faz a fonte ser automacao.

// MudarStatusPelaAutomacao põe a tarefa no status, na lista dela, no fim da coluna.
func MudarStatusPelaAutomacao(ctx context.Context, b Transacional, tenant, id, statusID pgtype.UUID) error {
	_, err := mudarLugar(ctx, b, identidadeDoAgente(tenant), id, statusID, pgtype.UUID{}, nil)
	return erroDaAutomacao(err)
}

// MoverListaPelaAutomacao muda a lista principal. O status fica o mesmo se vale no destino; senão vai o primeiro do
// mesmo grupo, ou o primeiro do destino. Lista apagada é ErrNoNaoEncontrado. O status é decidido com a linha travada.
func MoverListaPelaAutomacao(ctx context.Context, b Transacional, tenant, id, listaID pgtype.UUID) error {
	quem := identidadeDoAgente(tenant)
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		return moverParaLista(ctx, tx, quem, id, listaID)
	})
	return erroDaAutomacao(err)
}

// moverParaLista muda a lista principal na transação, com o status decidido com a linha travada.
func moverParaLista(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id, listaID pgtype.UUID) error {
	antes, err := travarParaMudar(ctx, tx, quem, id)
	if err != nil {
		return err
	}
	t, err := AlvoDaTarefa(ctx, tx, quem.TenantID, id)
	if err != nil {
		return err
	}
	vigor, err := db.New(tx).StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: quem.TenantID, ListaID: listaID})
	if err != nil {
		return fmt.Errorf("status da lista de destino: %w", err)
	}
	if len(vigor) == 0 {
		return ErrNoNaoEncontrado
	}
	_, err = lugarTravado(ctx, tx, quem, antes, statusNoDestino(vigor, t.StatusID, t.Grupo), listaID, nil)
	return err
}

func statusNoDestino(vigor []db.StatusEmVigorDaListaRow, atual pgtype.UUID, grupo string) pgtype.UUID {
	if i := slices.IndexFunc(vigor, func(s db.StatusEmVigorDaListaRow) bool { return s.ID == atual }); i >= 0 {
		return atual
	}
	if i := slices.IndexFunc(vigor, func(s db.StatusEmVigorDaListaRow) bool { return s.Grupo == grupo }); i >= 0 {
		return vigor[i].ID
	}
	return vigor[0].ID
}

// DefinirPrioridadePelaAutomacao troca a prioridade (a coluna não aceita vazio).
func DefinirPrioridadePelaAutomacao(ctx context.Context, b Transacional, tenant, id pgtype.UUID, prioridade string) error {
	return editarPelaAutomacao(ctx, b, tenant, id, func(pgx.Tx) (Edicao, error) {
		var e Edicao
		e.Campos.Prioridade = pgtype.Text{String: prioridade, Valid: true}
		return e, nil
	})
}

// DefinirResponsaveisPelaAutomacao adiciona, remove ou substitui os responsáveis; quem entra tem que ser da equipe ativa.
func DefinirResponsaveisPelaAutomacao(ctx context.Context, b Transacional, tenant, id pgtype.UUID, modo string, ids []pgtype.UUID) error {
	if modo != ModoRemover {
		fora, err := ForaDaEquipe(ctx, b, tenant, ids)
		if err != nil {
			return err
		}
		if len(fora) > 0 {
			return ErrForaDaEquipe
		}
	}
	return editarPelaAutomacao(ctx, b, tenant, id, func(tx pgx.Tx) (Edicao, error) {
		atuais, _, _, err := listasDaTarefa(ctx, db.New(tx), tenant, id)
		if err != nil {
			return Edicao{}, err
		}
		var e Edicao
		e.ResponsavelIDs = responsaveisDoModo(atuais, modo, ids)
		e.Campos.MudarResponsavel, e.Campos.ResponsavelID = true, primeiroDe(e.ResponsavelIDs)
		return e, nil
	})
}

// responsaveisDoModo monta a lista nova; o principal (o primeiro) continua o primeiro quando fica.
func responsaveisDoModo(atuais []string, modo string, ids []pgtype.UUID) []pgtype.UUID {
	if modo == ModoSubstituir {
		return slices.Clone(ids)
	}
	novos := []pgtype.UUID{}
	for _, s := range atuais {
		var u pgtype.UUID
		if u.Scan(s) == nil && (modo != ModoRemover || !slices.Contains(ids, u)) {
			novos = append(novos, u)
		}
	}
	for _, u := range ids {
		if modo == ModoAdicionar && !slices.Contains(novos, u) {
			novos = append(novos, u)
		}
	}
	return novos
}

// MarcarTagPelaAutomacao põe (por = true) ou tira a tag; a tag tem que ser do espaço da tarefa.
func MarcarTagPelaAutomacao(ctx context.Context, b Transacional, tenant, id, tagID pgtype.UUID, por bool) error {
	return editarPelaAutomacao(ctx, b, tenant, id, func(tx pgx.Tx) (Edicao, error) {
		q := db.New(tx)
		fora, err := q.TagsForaDoEspacoDaTarefa(ctx, db.TagsForaDoEspacoDaTarefaParams{TenantID: tenant, TagIds: []pgtype.UUID{tagID}, TarefaID: id})
		if err != nil {
			return Edicao{}, fmt.Errorf("conferir tag: %w", err)
		}
		if len(fora) > 0 {
			return Edicao{}, ErrTagForaDoEspaco
		}
		_, _, tags, err := listasDaTarefa(ctx, q, tenant, id)
		if err != nil {
			return Edicao{}, err
		}
		var e Edicao
		e.TagIDs = []pgtype.UUID{}
		for _, s := range tags {
			var g pgtype.UUID
			if g.Scan(s) == nil && g != tagID {
				e.TagIDs = append(e.TagIDs, g)
			}
		}
		if por {
			e.TagIDs = append(e.TagIDs, tagID)
		}
		return e, nil
	})
}

// editarPelaAutomacao trava a linha, monta a edição contra o estado travado e grava pelo editarNaTransacao da tela.
func editarPelaAutomacao(ctx context.Context, b Transacional, tenant, id pgtype.UUID, montar func(pgx.Tx) (Edicao, error)) error {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		if _, err := travarLinha(ctx, tx, tenant, id); err != nil {
			return err
		}
		e, err := montar(tx)
		if err != nil {
			return err
		}
		e.Campos.TenantID, e.Campos.ID, e.Campos.DuracaoPadrao = tenant, id, duracaoPadrao
		return editarNaTransacao(ctx, tx, identidadeDoAgente(tenant), e)
	})
	return erroDaAutomacao(err)
}

// erroDaAutomacao troca a recusa de regra da tela pelo motivo que a ação de automação entende.
func erroDaAutomacao(err error) error {
	if r, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		switch r.Titulo {
		case tituloStatusNaLista:
			return ErrStatusForaDaLista
		case tituloTags:
			return ErrTagForaDoEspaco
		}
	}
	if v, ok := errors.AsType[*ErrVinculo](err); ok && v.Titulo == tituloResponsavel {
		return ErrForaDaEquipe
	}
	return err
}

// ErrSemSprintAtual diz que a pasta de sprints não tem sprint atual (a ação mandar_para_sprint_atual fica pulada).
var ErrSemSprintAtual = errors.New("tarefa: a pasta não tem sprint atual")

// MandarParaSprintAtualPelaAutomacao põe a tarefa como lista principal na sprint atual da pasta (spec 055-J).
func MandarParaSprintAtualPelaAutomacao(ctx context.Context, b Transacional, tenant, id, pastaID pgtype.UUID) error {
	quem := identidadeDoAgente(tenant)
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		atual, err := db.New(tx).SprintAtualDaPasta(ctx, db.SprintAtualDaPastaParams{TenantID: tenant, PastaID: pastaID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSemSprintAtual
		}
		if err != nil {
			return fmt.Errorf("sprint atual: %w", err)
		}
		return moverParaLista(ctx, tx, quem, id, atual.ID)
	})
	return erroDaAutomacao(err)
}

// PastaDeSprintsExiste diz se a pasta é de sprints neste tenant (validar a ação ao salvar).
func PastaDeSprintsExiste(ctx context.Context, b Banco, tenant, pastaID pgtype.UUID) (bool, error) {
	_, err := db.New(b).SprintsConfigDaPasta(ctx, db.SprintsConfigDaPastaParams{TenantID: tenant, PastaID: pastaID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("conferir pasta de sprints: %w", err)
	}
	return true, nil
}
