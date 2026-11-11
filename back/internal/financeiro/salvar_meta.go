package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// tarefasMax é o maxItems das tarefas no contrato.
const tarefasMax = 50

// observacaoMax é o maxLength de observacao no contrato e no CHECK da 0117.
const observacaoMax = 2000

// NovaMeta é o corpo de PUT /v1/metas-financeiras: a meta e a lista de tarefas como ficou na tela.
type NovaMeta struct {
	Periodo           string       `json:"periodo"`
	Inicio            string       `json:"inicio"`
	ValorAlvoCentavos int64        `json:"valorAlvoCentavos"`
	Observacao        *string      `json:"observacao"`
	Tarefas           []NovaTarefa `json:"tarefas"`
}

// NovaTarefa leva o id quando já existia: assim quem já marcou "feito" não perde a marca (item 19).
type NovaTarefa struct {
	ID                    *string `json:"id"`
	ResponsavelID         *string `json:"responsavelId"`
	Descricao             string  `json:"descricao"`
	ValorEsperadoCentavos *int64  `json:"valorEsperadoCentavos"`
}

// SalvarMeta grava a meta do período (upsert pelo início do período) e sincroniza as tarefas numa transação.
func SalvarMeta(ctx context.Context, b Transacional, quem sessao.Identidade, m NovaMeta) (Meta, error) {
	inicio, err := validarMeta(m)
	if err != nil {
		return Meta{}, err
	}
	var id pgtype.UUID
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		id, err = q.GravarMeta(ctx, db.GravarMetaParams{TenantID: quem.TenantID, Periodo: m.Periodo, Inicio: dia(inicio),
			ValorAlvoCentavos: m.ValorAlvoCentavos, Observacao: textoOpcional(m.Observacao), CriadoPor: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("gravar meta: %w", err)
		}
		return sincronizarTarefas(ctx, q, quem.TenantID, id, m.Tarefas)
	})
	if err != nil {
		return Meta{}, err
	}
	metas, err := ListarMetas(ctx, b, quem.TenantID, m.Periodo)
	if err != nil {
		return Meta{}, err
	}
	for _, x := range metas {
		if x.ID == id.String() {
			return x, nil
		}
	}
	return Meta{}, ErrMetaNaoEncontrada
}

// validarMeta devolve o início do período que contém a data pedida.
func validarMeta(m NovaMeta) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, m.Inicio)
	switch {
	case m.Periodo != Mensal && m.Periodo != Semanal:
		return time.Time{}, &ErrValidacao{"Período inválido"}
	case err != nil:
		return time.Time{}, &ErrValidacao{"Data de início inválida"}
	case m.ValorAlvoCentavos <= 0:
		return time.Time{}, &ErrValidacao{"O valor da meta precisa ser maior que zero"}
	case m.Observacao != nil && len([]rune(*m.Observacao)) > observacaoMax:
		return time.Time{}, &ErrValidacao{"Observação longa demais"}
	case len(m.Tarefas) > tarefasMax:
		return time.Time{}, &ErrValidacao{"Tarefas demais"}
	}
	for _, t := range m.Tarefas {
		if n := len([]rune(strings.TrimSpace(t.Descricao))); n == 0 || n > 500 {
			return time.Time{}, &ErrValidacao{"Toda tarefa precisa de descrição"}
		}
		if t.ValorEsperadoCentavos != nil && *t.ValorEsperadoCentavos < 0 {
			return time.Time{}, &ErrValidacao{"Valor esperado não pode ser negativo"}
		}
	}
	return periodoDe(m.Periodo, d).Inicio, nil
}

// sincronizarTarefas apaga a que saiu da lista, atualiza a que já existia e cria a nova, na ordem da tela.
func sincronizarTarefas(ctx context.Context, q *db.Queries, tenant, meta pgtype.UUID, tarefas []NovaTarefa) error {
	manter := []pgtype.UUID{} // nunca nil: ANY(NULL) não apagaria nada
	if err := conferirResponsaveis(ctx, q, tenant, tarefas); err != nil {
		return err
	}
	for _, t := range tarefas {
		if t.ID != nil {
			var id pgtype.UUID
			if id.Scan(*t.ID) != nil {
				return &ErrReferencia{"Tarefa não pertence a esta meta"}
			}
			manter = append(manter, id)
		}
	}
	if err := q.ApagarTarefasForaDaLista(ctx, db.ApagarTarefasForaDaListaParams{TenantID: tenant, MetaID: meta, Manter: manter}); err != nil {
		return fmt.Errorf("apagar tarefas: %w", err)
	}
	for ordem, t := range tarefas {
		if err := gravarTarefa(ctx, q, tenant, meta, int32(ordem), t); err != nil {
			return err
		}
	}
	return nil
}

// conferirResponsaveis recusa com 422 o responsável que não é usuário do escritório, numa consulta só.
func conferirResponsaveis(ctx context.Context, q *db.Queries, tenant pgtype.UUID, tarefas []NovaTarefa) error {
	unicos := map[pgtype.UUID]bool{}
	for _, t := range tarefas {
		var id pgtype.UUID
		if t.ResponsavelID != nil {
			if id.Scan(*t.ResponsavelID) != nil {
				return &ErrReferencia{"Responsável não encontrado"}
			}
			unicos[id] = true
		}
	}
	if len(unicos) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, 0, len(unicos))
	for id := range unicos {
		ids = append(ids, id)
	}
	n, err := q.UsuariosDoTenant(ctx, db.UsuariosDoTenantParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return fmt.Errorf("responsáveis das tarefas: %w", err)
	}
	if n != int64(len(ids)) {
		return &ErrReferencia{"Responsável não encontrado"}
	}
	return nil
}

func gravarTarefa(ctx context.Context, q *db.Queries, tenant, meta pgtype.UUID, ordem int32, t NovaTarefa) error {
	var resp pgtype.UUID
	if t.ResponsavelID != nil {
		_ = resp.Scan(*t.ResponsavelID) // já validado em conferirResponsaveis
	}
	desc, valor := strings.TrimSpace(t.Descricao), inteiro(t.ValorEsperadoCentavos)
	if t.ID == nil {
		err := q.CriarTarefa(ctx, db.CriarTarefaParams{TenantID: tenant, MetaID: meta, ResponsavelID: resp,
			Descricao: desc, ValorEsperadoCentavos: valor, Ordem: ordem})
		return wrap("criar tarefa", err)
	}
	var id pgtype.UUID
	_ = id.Scan(*t.ID) // já validado em sincronizarTarefas
	n, err := q.AtualizarTarefa(ctx, db.AtualizarTarefaParams{TenantID: tenant, MetaID: meta, ID: id, ResponsavelID: resp,
		Descricao: desc, ValorEsperadoCentavos: valor, Ordem: ordem})
	if err != nil {
		return fmt.Errorf("atualizar tarefa: %w", err)
	}
	if n == 0 {
		return &ErrReferencia{"Tarefa não pertence a esta meta"}
	}
	return nil
}

func wrap(onde string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", onde, err)
	}
	return nil
}

// ErrValidacao é o corpo fora da regra; vira 422 com o título.
type ErrValidacao struct{ Titulo string }

func (e *ErrValidacao) Error() string { return e.Titulo }

func salvarMetaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var m NovaMeta
		if err := lerCorpo(r, &m); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		meta, err := SalvarMeta(r.Context(), b, quem, m)
		if err != nil {
			falhar(w, r, "salvar meta", err)
			return
		}
		responder(w, http.StatusOK, meta)
	}
}

// erroDa038C traduz os erros próprios da 038-C; false deixa o resto para falhar.
func erroDa038C(w http.ResponseWriter, err error) bool {
	if v, ok := errors.AsType[*ErrValidacao](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, v.Titulo)
		return true
	}
	switch {
	case errors.Is(err, ErrSoResponsavel):
		sessao.Problema(w, http.StatusForbidden, "Só o responsável ou o administrador marca esta tarefa")
	case errors.Is(err, ErrMetaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "Meta não encontrada")
	case errors.Is(err, ErrTarefaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "Tarefa não encontrada")
	default:
		return false
	}
	return true
}
