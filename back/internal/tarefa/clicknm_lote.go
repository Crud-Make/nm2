package tarefa

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// loteMax é o maxItems de ids no POST /v1/tarefas/lote.
const loteMax = 100

// Erros por item do lote (ResultadoLote do contrato).
const (
	loteNaoEncontrada = "nao_encontrada"
	loteInvalido      = "invalido"
	loteConflito      = "conflito"
)

// PedidoLote é uma ação com o valor dela, para até 100 tarefas.
type PedidoLote struct {
	IDs            []pgtype.UUID
	Acao           string
	StatusID       pgtype.UUID
	ListaID        pgtype.UUID
	ResponsavelIDs []pgtype.UUID
	Prazo          pgtype.Timestamptz
	Prioridade     string
	TagIDs         []pgtype.UUID
}

// ItemLote é o resultado de uma tarefa do lote.
type ItemLote struct {
	ID     string `json:"id"`
	Ok     bool   `json:"ok"`
	Erro   string `json:"erro,omitempty"`
	NovaID string `json:"novaId,omitempty"`
}

// Lote aplica a ação a cada tarefa na sua transação, pelos mesmos casos de uso das rotas de uma tarefa; o que falha
// numa não desfaz as outras. Tarefa de espaço privado sem acesso dá nao_encontrada.
func Lote(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, p PedidoLote) ([]ItemLote, error) {
	itens := make([]ItemLote, 0, len(p.IDs))
	for _, id := range p.IDs {
		item := ItemLote{ID: id.String()}
		nova, err := aplicarNoLote(ctx, b, d, quem, id, p)
		erro, inesperado := erroDoLote(err)
		if inesperado != nil {
			return nil, inesperado
		}
		item.Ok, item.Erro = erro == "", erro
		if nova.Valid {
			item.NovaID = nova.String()
		}
		itens = append(itens, item)
	}
	slog.InfoContext(ctx, "tarefa: lote", "tenant_id", quem.TenantID.String(), "acao", p.Acao, "quantidade", len(itens))
	return itens, nil
}

func aplicarNoLote(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID, p PedidoLote) (pgtype.UUID, error) {
	if _, err := tarefaVisivel(ctx, b, quem, id); err != nil {
		return pgtype.UUID{}, err
	}
	switch p.Acao {
	case "status", "lista":
		_, err := MudarLugar(ctx, b, quem, id, p.StatusID, p.ListaID)
		return pgtype.UUID{}, err
	case "duplicar":
		t, err := DuplicarTarefa(ctx, b, quem, id, false, false, "")
		if err != nil {
			return pgtype.UUID{}, err
		}
		var nova pgtype.UUID
		return nova, nova.Scan(t.ID)
	case "apagar":
		return pgtype.UUID{}, Apagar(ctx, b, quem.TenantID, id)
	case "tags":
		e, err := tagsSomadas(ctx, b, quem.TenantID, id, p.TagIDs)
		if err != nil {
			return pgtype.UUID{}, err
		}
		_, err = Editar(ctx, b, d, quem, id, e)
		return pgtype.UUID{}, err
	}
	_, err := Editar(ctx, b, d, quem, id, edicaoDoLote(p))
	return pgtype.UUID{}, err
}

// edicaoDoLote monta a edição das ações responsaveis, prazo, prioridade e arquivar.
func edicaoDoLote(p PedidoLote) Edicao {
	var e Edicao
	switch p.Acao {
	case "responsaveis":
		e.ResponsavelIDs = semNulo(p.ResponsavelIDs)
		e.Campos.MudarResponsavel = true
		if len(p.ResponsavelIDs) > 0 {
			e.Campos.ResponsavelID = p.ResponsavelIDs[0]
		}
	case "prazo":
		e.Campos.MudarPrazo, e.Campos.Prazo = true, p.Prazo
	case "prioridade":
		e.Campos.Prioridade = pgtype.Text{String: p.Prioridade, Valid: true}
	case "arquivar":
		e.Campos.MudarArquivada, e.Campos.Arquivada = true, true
	}
	return e
}

// tagsSomadas é a edição que acrescenta as tags às que a tarefa já tem (o lote acrescenta; o PATCH troca).
func tagsSomadas(ctx context.Context, b Banco, tenant, id pgtype.UUID, novas []pgtype.UUID) (Edicao, error) {
	ts, err := db.New(b).TagsDasTarefas(ctx, db.TagsDasTarefasParams{TenantID: tenant, TarefaIds: []pgtype.UUID{id}})
	if err != nil {
		return Edicao{}, embrulhar("tags da tarefa", err)
	}
	todas := make([]pgtype.UUID, 0, len(ts)+len(novas))
	vistas := map[pgtype.UUID]bool{}
	for _, t := range ts {
		vistas[t.ID] = true
		todas = append(todas, t.ID)
	}
	for _, n := range novas {
		if !vistas[n] {
			todas = append(todas, n)
		}
	}
	var e Edicao
	e.TagIDs = todas
	return e, nil
}

// erroDoLote classifica o erro do item; o que não é de regra nem de corrida volta como inesperado (500).
func erroDoLote(err error) (string, error) {
	if err == nil {
		return "", nil
	}
	if errors.Is(err, ErrNaoEncontrada) || errors.Is(err, ErrNoNaoEncontrado) {
		return loteNaoEncontrada, nil
	}
	if r, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		if r.Status == 409 {
			return loteConflito, nil
		}
		return loteInvalido, nil
	}
	if _, ok := errors.AsType[*ErrVinculo](err); ok || errors.Is(err, ErrPedidoInvalido) || errors.Is(err, ErrTransicao) {
		return loteInvalido, nil
	}
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pg.Code {
		case "40001", "40P01":
			return loteConflito, nil
		case "23503", "23514":
			return loteInvalido, nil
		}
	}
	return "", err
}
