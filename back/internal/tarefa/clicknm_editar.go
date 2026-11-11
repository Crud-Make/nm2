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

// editarNaTransacao trava a linha (o "antes" do histórico), confere as regras contra ela e grava.
func editarNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, e Edicao) error {
	antes, err := travarParaEditar(ctx, tx, quem, e.Campos)
	if err != nil {
		return err
	}
	extras, err := gravarComListas(ctx, tx, quem, antes, e)
	if err != nil {
		return err
	}
	if err := registrarEscrita(ctx, tx, quem, antes, extras...); err != nil {
		return err
	}
	if e.Campos.MudarPrazo {
		depois, err := travarLinha(ctx, tx, quem.TenantID, antes.ID)
		if err != nil {
			return err
		}
		if err := reagendarDependentes(ctx, tx, antes, depois); err != nil {
			return err
		}
	}
	return avisarSeNaLista(ctx, db.New(tx), quem.TenantID, antes.ListaID)
}

// travarParaEditar confere o acesso, trava a linha e confere a edição contra ela; trocar o pai trava a árvore antes
// da linha (como o lugar): duas trocas cruzadas não fecham um ciclo.
func travarParaEditar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p db.EditarTarefaParams) (db.Tarefa, error) {
	if p.MudarPai {
		if err := travarArvore(ctx, db.New(tx), quem.TenantID); err != nil {
			return db.Tarefa{}, err
		}
	}
	if _, err := tarefaVisivel(ctx, tx, quem, p.ID); err != nil {
		return db.Tarefa{}, err
	}
	antes, err := travarLinha(ctx, tx, quem.TenantID, p.ID)
	if err != nil {
		return antes, err
	}
	return antes, conferirEdicao(ctx, tx, quem, antes, p)
}

// gravarComListas grava as colunas e as listas; devolve as mudanças das listas para o histórico.
func gravarComListas(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, antes db.Tarefa, e Edicao) ([]Mudanca, error) {
	p, q := e.Campos, db.New(tx)
	mexeListas := !e.vazia() || p.MudarResponsavel
	var resp, obs, tags []string
	var err error
	if mexeListas {
		if resp, obs, tags, err = listasDaTarefa(ctx, q, quem.TenantID, p.ID); err != nil {
			return nil, err
		}
		if p.MudarResponsavel && e.ResponsavelIDs == nil {
			e.ResponsavelIDs = trocarPrincipal(resp, antes.ResponsavelID, p.ResponsavelID)
		}
	}
	if err := gravarEdicao(ctx, tx, quem, p); err != nil {
		return nil, err
	}
	if err := aplicarListas(ctx, tx, quem.TenantID, p.ID, e.Listas); err != nil || !mexeListas {
		return nil, err
	}
	return mudancasDasListas(ctx, q, quem.TenantID, p.ID, resp, obs, tags)
}

// conferirEdicao: pai sem ciclo e em até 7 níveis; início até o prazo e tipo do escritório só no tipo tarefa (422).
func conferirEdicao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, antes db.Tarefa, p db.EditarTarefaParams) error {
	if p.MudarPai && p.TarefaPaiID.Valid {
		if _, err := conferirPai(ctx, tx, quem, p.TarefaPaiID, p.ID); err != nil {
			return err
		}
	}
	inicio, prazo, tipoID := antes.Inicio, antes.Prazo, antes.TipoID
	tipo := pgtype.Text{String: antes.Tipo, Valid: true}
	if p.MudarInicio {
		inicio = p.Inicio
	}
	if p.MudarPrazo {
		prazo = p.Prazo
	}
	if p.Tipo.Valid {
		tipo = p.Tipo
	}
	if p.MudarTipoID {
		tipoID = p.TipoID
	}
	if t := conferirDatasETipo(inicio, prazo, tipo, tipoID); t != "" {
		return regra422(t)
	}
	return nil
}

// gravarEdicao grava as colunas e publica tarefa.atribuida.v1 quando o responsável principal muda.
func gravarEdicao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p db.EditarTarefaParams) error {
	r, err := db.New(tx).EditarTarefa(ctx, p)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrada
	}
	if v, ok := errors.AsType[*ErrVinculo](vinculoDaFK(err)); ok {
		return v
	}
	if err != nil {
		return fmt.Errorf("editar tarefa: %w", err)
	}
	if !r.ResponsavelID.Valid || r.ResponsavelID == r.ResponsavelAnterior {
		return nil
	}
	// a chave leva o anterior e o novo: devolver a quem já teve a tarefa é outra atribuição
	chave := r.ID.String() + "|" + idOuVazio(r.ResponsavelAnterior) + "|" + r.ResponsavelID.String()
	dados := dadosDoFato(r.ID, fonteDe(ctx, quem)).ComID("responsavelId", r.ResponsavelID)
	return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoAtribuida, Chave: chave, Dados: dados})
}

// trocarPrincipal é o responsavelId da 045 sobre a lista: o novo entra no lugar do principal, os outros ficam; sem
// responsável (null), a lista esvazia.
func trocarPrincipal(atuais []string, antigo, novo pgtype.UUID) []pgtype.UUID {
	if !novo.Valid {
		return []pgtype.UUID{}
	}
	ids := []pgtype.UUID{novo}
	for _, s := range atuais {
		var id pgtype.UUID
		if id.Scan(s) == nil && id != antigo && id != novo {
			ids = append(ids, id)
		}
	}
	return ids
}

// mudancasDasListas compara as listas de antes com as gravadas.
func mudancasDasListas(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, resp, obs, tags []string) ([]Mudanca, error) {
	r2, o2, t2, err := listasDaTarefa(ctx, q, tenant, id)
	if err != nil {
		return nil, err
	}
	var ms []Mudanca
	for _, m := range []Mudanca{{"responsaveis", resp, r2}, {"observadores", obs, o2}, {"tags", tags, t2}} {
		if !slices.Equal(m.Antes.([]string), m.Depois.([]string)) {
			ms = append(ms, m)
		}
	}
	return ms, nil
}

// avisarSeNaLista manda o clicknm.mudou.v1 quando a tarefa está numa lista (a tela da lista relê).
func avisarSeNaLista(ctx context.Context, q *db.Queries, tenant, lista pgtype.UUID) error {
	if !lista.Valid {
		return nil
	}
	return avisarClickNM(ctx, q, tenant, pgtype.UUID{}, lista)
}
