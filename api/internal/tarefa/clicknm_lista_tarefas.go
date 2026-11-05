package tarefa

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const porPaginaLista = 200

type (
	itemStatusLista struct {
		ID    string `json:"id"`
		Nome  string `json:"nome"`
		Cor   string `json:"cor"`
		Grupo string `json:"grupo"`
		Ordem int32  `json:"ordem"`
	}
	conjuntoEmVigor struct {
		Herdado  bool              `json:"herdado"`
		DonoTipo string            `json:"donoTipo"`
		DonoID   string            `json:"donoId"`
		Itens    []itemStatusLista `json:"itens"`
	}
	tarefaNaLista struct {
		ID          string       `json:"id"`
		Descricao   string       `json:"descricao"`
		StatusID    string       `json:"statusId"`
		Responsavel *Responsavel `json:"responsavel,omitempty"`
		Prioridade  string       `json:"prioridade"`
		Prazo       *time.Time   `json:"prazo,omitempty"`
		Fatal       bool         `json:"fatal"`
	}
	// PaginaDaLista é a resposta do GET listas/{id}/tarefas.
	PaginaDaLista struct {
		Status  conjuntoEmVigor `json:"status"`
		Tarefas []tarefaNaLista `json:"tarefas"`
		TemMais bool            `json:"temMais"`
	}
)

// TarefasDaListaClickNM devolve as tarefas na ordem dos status em vigor, 200 por página; fechadas só se pedidas.
func TarefasDaListaClickNM(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, fechadas bool, pagina int) (PaginaDaLista, error) {
	q := db.New(b)
	l, err := listaVisivel(ctx, q, quem, id)
	if err != nil {
		return PaginaDaLista{}, err
	}
	sts, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: quem.TenantID, ListaID: id})
	if err != nil {
		return PaginaDaLista{}, fmt.Errorf("status em vigor: %w", err)
	}
	contas, err := q.ContarTarefasDaLista(ctx, db.ContarTarefasDaListaParams{TenantID: quem.TenantID, ListaID: id})
	if err != nil {
		return PaginaDaLista{}, fmt.Errorf("contar tarefas: %w", err)
	}
	total := map[pgtype.UUID]int64{}
	for _, c := range contas {
		total[c.StatusID] = c.Total
	}
	saida := PaginaDaLista{Status: conjuntoDe(l, sts), Tarefas: []tarefaNaLista{}}
	ini, fim := int64(pagina-1)*porPaginaLista, int64(pagina)*porPaginaLista
	var corrido int64
	for _, s := range sts {
		if s.Grupo == GrupoFechado && !fechadas {
			continue
		}
		de, ate := max(ini, corrido), min(fim, corrido+total[s.ID])
		if ate > de {
			if err := paginaDoStatus(ctx, q, quem.TenantID, id, s.ID, de-corrido, ate-de, &saida); err != nil {
				return saida, err
			}
		}
		corrido += total[s.ID]
	}
	saida.TemMais = corrido > fim
	return saida, nil
}

func paginaDoStatus(ctx context.Context, q *db.Queries, tenant, lista, status pgtype.UUID, desloc, n int64, saida *PaginaDaLista) error {
	ts, err := q.TarefasDaLista(ctx, db.TarefasDaListaParams{
		TenantID: tenant, ListaID: lista, StatusID: status, Deslocamento: int32(desloc), Limite: int32(n), //nolint:gosec // até 200 × página do int
	})
	if err != nil {
		return fmt.Errorf("tarefas da lista: %w", err)
	}
	for _, t := range ts {
		saida.Tarefas = append(saida.Tarefas, tarefaNaLista{
			ID: t.ID.String(), Descricao: t.Descricao, StatusID: t.StatusID.String(),
			Responsavel: responsavel(t.ResponsavelID, t.ResponsavelNome), Prioridade: t.Prioridade,
			Prazo: instante(t.Prazo), Fatal: t.Fatal,
		})
	}
	return nil
}

// conjuntoDe diz de quem são os status em vigor: lista própria → pasta própria → espaço.
func conjuntoDe(l db.BuscarListaRow, sts []db.StatusEmVigorDaListaRow) conjuntoEmVigor {
	c := conjuntoEmVigor{Herdado: true, DonoTipo: "espaco", DonoID: l.EspacoID.String(), Itens: []itemStatusLista{}}
	switch {
	case l.StatusProprios:
		c.Herdado, c.DonoTipo, c.DonoID = false, "lista", l.ID.String()
	case l.PastaPropria:
		c.DonoTipo, c.DonoID = "pasta", l.PastaID.String()
	}
	for _, s := range sts {
		c.Itens = append(c.Itens, itemStatusLista{ID: s.ID.String(), Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, Ordem: s.Ordem})
	}
	return c
}

func tarefasDaListaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		pagina, err := strconv.Atoi(r.URL.Query().Get("pagina"))
		if r.URL.Query().Get("pagina") == "" {
			pagina, err = 1, nil
		}
		fechadas := r.URL.Query().Get("incluirFechadas") == "true"
		if err != nil || pagina < 1 || pagina > 1_000_000 {
			sessao.Problema(w, http.StatusBadRequest, "Página inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := TarefasDaListaClickNM(r.Context(), b, quem, id, fechadas, pagina)
		if err != nil {
			falharClickNM(w, r, "tarefas da lista", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
