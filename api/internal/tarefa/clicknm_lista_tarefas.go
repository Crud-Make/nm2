package tarefa

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const porPaginaLista = 200

// PaginaDaLista é a resposta do GET listas/{id}/tarefas.
type PaginaDaLista struct {
	Status  ConjuntoStatus `json:"status"`
	Tarefas []ItemDaLista  `json:"tarefas"`
	TemMais bool           `json:"temMais"`
}

// TarefasDaListaClickNM devolve as tarefas na ordem dos status em vigor, 200 por página; fechadas só se pedidas.
func TarefasDaListaClickNM(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, fechadas bool, pagina int) (PaginaDaLista, error) {
	q := db.New(b)
	l, err := ListaVisivel(ctx, q, quem, id)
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
	saida := PaginaDaLista{Status: conjuntoDe(quem.TenantID, l, sts), Tarefas: []ItemDaLista{}}
	var ids []pgtype.UUID
	var soma int64
	for _, s := range sts {
		if s.Grupo != GrupoFechado || fechadas {
			ids, soma = append(ids, s.ID), soma+total[s.ID]
		}
	}
	ts, err := q.TarefasDaLista(ctx, db.TarefasDaListaParams{TenantID: quem.TenantID, ListaID: id, StatusIds: ids,
		Deslocamento: int32((pagina - 1) * porPaginaLista), Limite: porPaginaLista, //nolint:gosec // página até 1.000.000 × 200 cabe
	})
	if err != nil {
		return saida, fmt.Errorf("tarefas da lista: %w", err)
	}
	for _, t := range ts {
		saida.Tarefas = append(saida.Tarefas, ItemDaLista{
			ID: t.ID.String(), Descricao: t.Descricao, StatusID: t.StatusID.String(),
			Responsavel: responsavel(t.ResponsavelID, t.ResponsavelNome), Prioridade: t.Prioridade,
			Prazo: Instante(t.Prazo), Fatal: t.Fatal, ClienteID: t.ClienteID,
		})
	}
	saida.TemMais = soma > int64(pagina)*porPaginaLista
	return saida, nil
}

// conjuntoDe diz de quem são os status em vigor: lista própria → pasta própria → espaço.
func conjuntoDe(tenant pgtype.UUID, l db.BuscarListaRow, sts []db.StatusEmVigorDaListaRow) ConjuntoStatus {
	n := noDaLista(tenant, l)
	c := ConjuntoStatus{Herdado: n.donoTipo != NoLista, DonoTipo: n.donoTipo, DonoID: n.donoID.String(), Itens: []StatusLista{}}
	for _, s := range sts {
		c.Itens = append(c.Itens, StatusLista{ID: s.ID.String(), Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, Ordem: s.Ordem,
			LimiteAndamento: limiteDe(s.LimiteAndamento)})
	}
	return c
}

func tarefasDaListaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := NoDoCaminho(w, r)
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
			FalharClickNM(w, r, "tarefas da lista", err)
			return
		}
		Responder(w, http.StatusOK, p)
	}
}
