package financeiro

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// porPagina é o lista-max do contrato.
const porPagina = 50

// Filtro é a busca da lista (item 5); campo vazio não filtra.
type Filtro struct {
	Busca                string
	ClienteID, ContatoID pgtype.UUID
	SoAtrasados          bool // parcela aberta vencida antes de hoje em São Paulo, honorário não cancelado
	Pagina               int
}

// Pagina é a resposta da lista: até 50 honorários e o total com os mesmos filtros.
type Pagina struct {
	Itens []Honorario `json:"itens"`
	Total int64       `json:"total"`
}

// Listar devolve os honorários do escritório, mais novos primeiro, com as parcelas em ordem (item 5).
func Listar(ctx context.Context, b Banco, tenant pgtype.UUID, f Filtro, agora time.Time) (Pagina, error) {
	q := db.New(b)
	busca, palavras, hoje := pgtype.Text{String: f.Busca, Valid: f.Busca != ""}, contato.PalavrasDoNome(f.Busca), dia(hojeSP(agora))
	linhas, err := q.ListarHonorarios(ctx, db.ListarHonorariosParams{
		TenantID: tenant, ContatoID: f.ContatoID, ClienteID: f.ClienteID, Busca: busca, Palavras: palavras,
		SoAtrasados: f.SoAtrasados, Hoje: hoje,
		Limite: porPagina, Deslocamento: int32((max(f.Pagina, 1) - 1) * porPagina), //nolint:gosec // página limitada no handler
	})
	if err != nil {
		return Pagina{}, fmt.Errorf("listar honorários: %w", err)
	}
	total, err := q.ContarHonorarios(ctx, db.ContarHonorariosParams{TenantID: tenant, ContatoID: f.ContatoID, ClienteID: f.ClienteID,
		Busca: busca, Palavras: palavras, SoAtrasados: f.SoAtrasados, Hoje: hoje})
	if err != nil {
		return Pagina{}, fmt.Errorf("contar honorários: %w", err)
	}
	itens, err := comParcelas(ctx, q, tenant, linhas, agora)
	return Pagina{Itens: itens, Total: total}, err
}

// Ver devolve um honorário do escritório; de outro é ErrHonorarioNaoEncontrado.
func Ver(ctx context.Context, b Banco, tenant, id pgtype.UUID) (Honorario, error) {
	q := db.New(b)
	linhas, err := q.ListarHonorarios(ctx, db.ListarHonorariosParams{TenantID: tenant, ID: id, Limite: 1})
	if err != nil {
		return Honorario{}, fmt.Errorf("ver honorário: %w", err)
	}
	if len(linhas) == 0 {
		return Honorario{}, ErrHonorarioNaoEncontrado
	}
	itens, err := comParcelas(ctx, q, tenant, linhas, time.Now())
	if err != nil {
		return Honorario{}, err
	}
	return itens[0], nil
}

// comParcelas junta as parcelas da página numa consulta só.
func comParcelas(ctx context.Context, q *db.Queries, tenant pgtype.UUID, linhas []db.ListarHonorariosRow, agora time.Time) ([]Honorario, error) {
	itens := make([]Honorario, len(linhas))
	ids := make([]pgtype.UUID, len(linhas))
	pos := make(map[pgtype.UUID]int, len(linhas))
	for i, l := range linhas {
		itens[i], ids[i], pos[l.ID] = honorarioDe(l), l.ID, i
	}
	if len(ids) == 0 {
		return itens, nil
	}
	parcelas, err := q.ListarParcelas(ctx, db.ListarParcelasParams{TenantID: tenant, HonorarioIds: ids})
	if err != nil {
		return nil, fmt.Errorf("listar parcelas: %w", err)
	}
	hoje := hojeSP(agora)
	for _, p := range parcelas {
		i := pos[p.HonorarioID]
		itens[i].Parcelas = append(itens[i].Parcelas, parcelaDe(p, hoje))
	}
	return itens, nil
}

func listarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		consulta := r.URL.Query()
		f := Filtro{Busca: strings.TrimSpace(consulta.Get("busca")), Pagina: 1}
		if !uuidDaConsulta(consulta.Get("cliente"), &f.ClienteID) || !uuidDaConsulta(consulta.Get("contato"), &f.ContatoID) ||
			len(f.Busca) > 200 || strings.IndexByte(f.Busca, 0) >= 0 {
			sessao.Problema(w, http.StatusBadRequest, "Filtro inválido")
			return
		}
		if p := consulta.Get("pagina"); p != "" {
			n, err := strconv.Atoi(p)
			if err != nil || n < 1 || n > 10000 {
				sessao.Problema(w, http.StatusBadRequest, "Página inválida")
				return
			}
			f.Pagina = n
		}
		tenant, _ := sessao.TenantID(r.Context())
		pagina, err := Listar(r.Context(), b, tenant, f, time.Now())
		if err != nil {
			falhar(w, r, "listar honorários", err)
			return
		}
		responder(w, http.StatusOK, pagina)
	}
}

func uuidDaConsulta(s string, destino *pgtype.UUID) bool {
	return s == "" || destino.Scan(s) == nil
}
