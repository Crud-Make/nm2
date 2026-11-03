package financeiro

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// recebimentosMax é o lista-max do contrato: a tela soma o resumo sobre a lista (item 35), sem paginação.
const recebimentosMax = 1000

// ListaRecebimentos é a resposta da lista; total conta com os mesmos filtros, além do limite.
type ListaRecebimentos struct {
	Itens []Recebimento `json:"itens"`
	Total int64         `json:"total"`
}

// ListarRecebimentos devolve os recebimentos do escritório pela data prevista (item 33); tipo e status vazios não filtram.
func ListarRecebimentos(ctx context.Context, b Banco, tenant pgtype.UUID, tipo, status string, agora time.Time) (ListaRecebimentos, error) {
	q := db.New(b)
	t, s := texto(tipo), texto(status)
	linhas, err := q.ListarRecebimentos(ctx, db.ListarRecebimentosParams{TenantID: tenant, Tipo: t, Status: s, Limite: recebimentosMax})
	if err != nil {
		return ListaRecebimentos{}, fmt.Errorf("listar recebimentos: %w", err)
	}
	total, err := q.ContarRecebimentos(ctx, db.ContarRecebimentosParams{TenantID: tenant, Tipo: t, Status: s})
	if err != nil {
		return ListaRecebimentos{}, fmt.Errorf("contar recebimentos: %w", err)
	}
	hoje := hojeSP(agora)
	itens := make([]Recebimento, len(linhas))
	for i, l := range linhas {
		itens[i] = recebimentoDe(l, hoje)
	}
	return ListaRecebimentos{Itens: itens, Total: total}, nil
}

// VerRecebimento devolve um recebimento do escritório; de outro é ErrRecebimentoNaoEncontrado.
func VerRecebimento(ctx context.Context, b Banco, tenant, id pgtype.UUID, agora time.Time) (Recebimento, error) {
	linhas, err := db.New(b).ListarRecebimentos(ctx, db.ListarRecebimentosParams{TenantID: tenant, ID: id, Limite: 1})
	if err != nil {
		return Recebimento{}, fmt.Errorf("ver recebimento: %w", err)
	}
	if len(linhas) == 0 {
		return Recebimento{}, ErrRecebimentoNaoEncontrado
	}
	return recebimentoDe(linhas[0], hojeSP(agora)), nil
}

// FiltroRecebimentoValido diz se tipo e status são os do contrato; vazio não filtra. A rota e o agente usam o mesmo.
func FiltroRecebimentoValido(tipo, status string) bool {
	return tiposRecebimento[tipo] && statusRecebimento[status]
}

var (
	tiposRecebimento  = map[string]bool{"": true, "administrativo": true, "judicial": true}
	statusRecebimento = map[string]bool{"": true, "aguardando": true, "pago": true, "cancelado": true}
)

func listarRecebimentosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, status := r.URL.Query().Get("tipo"), r.URL.Query().Get("status")
		if !FiltroRecebimentoValido(tipo, status) {
			sessao.Problema(w, http.StatusBadRequest, "Filtro inválido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		lista, err := ListarRecebimentos(r.Context(), b, tenant, tipo, status, time.Now())
		if err != nil {
			falhar(w, r, "listar recebimentos", err)
			return
		}
		responder(w, http.StatusOK, lista)
	}
}
