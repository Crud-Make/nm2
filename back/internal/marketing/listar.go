package marketing

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// porPagina é o lista-max do contrato.
const porPagina = 50

// Pagina é uma página da lista com o total da situação filtrada.
type Pagina struct {
	Itens []Conteudo `json:"itens"`
	Total int64      `json:"total"`
}

// Listar devolve os conteúdos do tenant, mais novos primeiro, filtrando pela situação se vier.
func Listar(ctx context.Context, b Banco, tenant pgtype.UUID, situacao pgtype.Text, pagina int32) (Pagina, error) {
	q := db.New(b)
	total, err := q.ContarConteudos(ctx, db.ContarConteudosParams{TenantID: tenant, Situacao: situacao})
	if err != nil {
		return Pagina{}, fmt.Errorf("contar conteúdos: %w", err)
	}
	linhas, err := q.ListarConteudos(ctx, db.ListarConteudosParams{
		TenantID: tenant, Situacao: situacao, Limite: porPagina, Deslocamento: (pagina - 1) * porPagina,
	})
	if err != nil {
		return Pagina{}, fmt.Errorf("listar conteúdos: %w", err)
	}
	p := Pagina{Itens: make([]Conteudo, 0, len(linhas)), Total: total}
	for _, l := range linhas {
		p.Itens = append(p.Itens, conteudoDe(l))
	}
	return p, nil
}

// filtrosDaURL lê situacao e pagina; valor fora do contrato devolve false (400).
func filtrosDaURL(r *http.Request) (pgtype.Text, int32, bool) {
	q := r.URL.Query()
	situacao := pgtype.Text{String: q.Get("situacao"), Valid: q.Get("situacao") != ""}
	if situacao.Valid && !situacoes[situacao.String] {
		return situacao, 0, false
	}
	pagina, ok := paginaDaURL(r)
	return situacao, pagina, ok
}

// paginaDaURL lê ?pagina (padrão 1); fora de 1..2^20 devolve false (400).
func paginaDaURL(r *http.Request) (int32, bool) {
	pagina := int64(1)
	if s := r.URL.Query().Get("pagina"); s != "" {
		var err error
		if pagina, err = strconv.ParseInt(s, 10, 32); err != nil || pagina < 1 || pagina > 1<<20 {
			return 0, false
		}
	}
	return int32(pagina), true
}

func listarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		situacao, pagina, ok := filtrosDaURL(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Filtros dos conteúdos inválidos")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := Listar(r.Context(), b, tenant, situacao, pagina)
		if err != nil {
			falhar(w, r, "listar conteúdos", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
