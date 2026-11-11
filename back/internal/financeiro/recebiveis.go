package financeiro

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// diasMax é o maior intervalo de vencimento aceito (dois meses cobrem a agenda e a semana).
const diasMax = 62

// Recebivel é a parcela com o cliente e a descrição do honorário (itens 14 e 15).
type Recebivel struct {
	ID            string     `json:"id"`
	HonorarioID   string     `json:"honorarioId"`
	Descricao     string     `json:"descricao"`
	Contato       Contato    `json:"contato"`
	Numero        int32      `json:"numero"`
	ValorCentavos int64      `json:"valorCentavos"`
	Vencimento    string     `json:"vencimento"`
	Situacao      string     `json:"situacao"`
	Vencida       bool       `json:"vencida"`
	PagoEm        *time.Time `json:"pagoEm,omitempty"`
}

// FiltroRecebiveis é o intervalo de vencimento e a situação (vazia: abertas e pagas de honorário não cancelado).
type FiltroRecebiveis struct {
	De, Ate  time.Time
	Situacao string
	Pagina   int
}

// PaginaRecebiveis é até porPagina parcelas e o total com os mesmos filtros.
type PaginaRecebiveis struct {
	Itens []Recebivel `json:"itens"`
	Total int64       `json:"total"`
}

// ListarRecebiveis devolve as parcelas do escritório que vencem no intervalo, por vencimento e cliente.
func ListarRecebiveis(ctx context.Context, b Banco, tenant pgtype.UUID, f FiltroRecebiveis, limite int, agora time.Time) (PaginaRecebiveis, error) {
	q := db.New(b)
	situacao := pgtype.Text{String: f.Situacao, Valid: f.Situacao != ""}
	linhas, err := q.ParcelasPorVencimento(ctx, db.ParcelasPorVencimentoParams{
		TenantID: tenant, De: dia(f.De), Ate: dia(f.Ate), Situacao: situacao,
		Limite: int32(limite), Deslocamento: int32((max(f.Pagina, 1) - 1) * limite), //nolint:gosec // limitados no handler
	})
	if err != nil {
		return PaginaRecebiveis{}, fmt.Errorf("listar recebíveis: %w", err)
	}
	total, err := q.ContarParcelasPorVencimento(ctx, db.ContarParcelasPorVencimentoParams{
		TenantID: tenant, De: dia(f.De), Ate: dia(f.Ate), Situacao: situacao,
	})
	if err != nil {
		return PaginaRecebiveis{}, fmt.Errorf("contar recebíveis: %w", err)
	}
	hoje := hojeSP(agora)
	itens := make([]Recebivel, len(linhas))
	for i, l := range linhas {
		itens[i] = recebivelDe(l, hoje)
	}
	return PaginaRecebiveis{Itens: itens, Total: total}, nil
}

func recebivelDe(l db.ParcelasPorVencimentoRow, hoje time.Time) Recebivel {
	r := Recebivel{
		ID: l.ID.String(), HonorarioID: l.HonorarioID.String(), Descricao: l.Descricao,
		Contato: Contato{ID: l.ContatoID.String(), Nome: l.ContatoNome}, Numero: l.Numero, ValorCentavos: l.ValorCentavos,
		Vencimento: l.Vencimento.Time.Format(time.DateOnly), Situacao: l.Situacao,
		Vencida: l.Situacao == "aberta" && l.Vencimento.Time.Before(hoje), PagoEm: instante(l.PagoEm),
	}
	if l.ContatoCanal == "whatsapp" {
		r.Contato.Telefone = l.ContatoIDExterno
	}
	return r
}

// filtroRecebiveisDe lê venceDe, venceAte, situacao e pagina; o título do erro vai no 400.
func filtroRecebiveisDe(r *http.Request) (FiltroRecebiveis, string) {
	c := r.URL.Query()
	de, errDe := time.Parse(time.DateOnly, c.Get("venceDe"))
	ate, errAte := time.Parse(time.DateOnly, c.Get("venceAte"))
	if errDe != nil || errAte != nil || ate.Before(de) || ate.Sub(de) > diasMax*24*time.Hour {
		return FiltroRecebiveis{}, "Intervalo de vencimento inválido"
	}
	f := FiltroRecebiveis{De: de, Ate: ate, Situacao: c.Get("situacao"), Pagina: 1}
	if s := f.Situacao; s != "" && s != "aberta" && s != "paga" && s != "cancelada" {
		return f, "Situação inválida"
	}
	if p := c.Get("pagina"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 10000 {
			return f, "Página inválida"
		}
		f.Pagina = n
	}
	return f, ""
}

func recebiveisHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, invalido := filtroRecebiveisDe(r)
		if invalido != "" {
			sessao.Problema(w, http.StatusBadRequest, invalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := ListarRecebiveis(r.Context(), b, tenant, f, porPagina, time.Now())
		if err != nil {
			falhar(w, r, "listar recebíveis", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
