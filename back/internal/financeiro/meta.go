package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Erros da 038-C; o handler traduz em 404 e 403.
var (
	ErrMetaNaoEncontrada   = errors.New("meta não encontrada")
	ErrTarefaNaoEncontrada = errors.New("tarefa não encontrada")
	// ErrSoResponsavel é o colaborador marcando tarefa de outro, ou tarefa sem dono (item 20).
	ErrSoResponsavel = errors.New("só o responsável ou o administrador marca esta tarefa")
)

// Meta é o schema MetaFinanceira: uma por período e início, com as tarefas da equipe em ordem (itens 18 e 19).
type Meta struct {
	ID                string   `json:"id"`
	Periodo           string   `json:"periodo"`
	Inicio            string   `json:"inicio"`
	ValorAlvoCentavos int64    `json:"valorAlvoCentavos"`
	Observacao        *string  `json:"observacao"`
	Tarefas           []Tarefa `json:"tarefas"`
}

// Tarefa é o schema TarefaMeta.
type Tarefa struct {
	ID                    string     `json:"id"`
	Responsavel           *Pessoa    `json:"responsavel"`
	Descricao             string     `json:"descricao"`
	ValorEsperadoCentavos *int64     `json:"valorEsperadoCentavos"`
	Concluida             bool       `json:"concluida"`
	ConcluidaEm           *time.Time `json:"concluidaEm"`
	Ordem                 int32      `json:"ordem"`
}

// ListarMetas devolve as metas do escritório, mais novas primeiro, com as tarefas numa consulta só.
func ListarMetas(ctx context.Context, b Banco, tenant pgtype.UUID, periodo string) ([]Meta, error) {
	q := db.New(b)
	linhas, err := q.ListarMetas(ctx, db.ListarMetasParams{TenantID: tenant, Periodo: pgtype.Text{String: periodo, Valid: periodo != ""}})
	if err != nil {
		return nil, fmt.Errorf("listar metas: %w", err)
	}
	metas, ids, porID := make([]Meta, len(linhas)), make([]pgtype.UUID, len(linhas)), map[pgtype.UUID]int{}
	for i, l := range linhas {
		metas[i] = Meta{ID: l.ID.String(), Periodo: l.Periodo, Inicio: l.Inicio.Time.Format(time.DateOnly),
			ValorAlvoCentavos: l.ValorAlvoCentavos, Observacao: textoDe(l.Observacao), Tarefas: []Tarefa{}}
		ids[i], porID[l.ID] = l.ID, i
	}
	tarefas, err := q.TarefasDasMetas(ctx, db.TarefasDasMetasParams{TenantID: tenant, Metas: ids})
	if err != nil {
		return nil, fmt.Errorf("tarefas das metas: %w", err)
	}
	for _, t := range tarefas {
		m := &metas[porID[t.MetaID]]
		m.Tarefas = append(m.Tarefas, Tarefa{ID: t.ID.String(), Responsavel: pessoa(t.ResponsavelID, t.ResponsavelNome),
			Descricao: t.Descricao, ValorEsperadoCentavos: inteiroDe(t.ValorEsperadoCentavos), Concluida: t.Concluida,
			ConcluidaEm: instante(t.ConcluidaEm), Ordem: t.Ordem})
	}
	return metas, nil
}

func textoDe(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func inteiroDe(n pgtype.Int8) *int64 {
	if !n.Valid {
		return nil
	}
	return &n.Int64
}

func listarMetasHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		periodo := r.URL.Query().Get("periodo")
		if periodo != "" && periodo != Mensal && periodo != Semanal {
			sessao.Problema(w, http.StatusBadRequest, "Período inválido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		metas, err := ListarMetas(r.Context(), b, tenant, periodo)
		if err != nil {
			falhar(w, r, "listar metas", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": metas})
	}
}
