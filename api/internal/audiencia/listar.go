package audiencia

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Página: até 50 (x-limites); a lista do NM ONE não pagina, então o padrão é o máximo.
const (
	porPaginaMax = 50
	buscaMax     = 100
)

// Pagina é uma página da lista com o total que passa nos filtros.
type Pagina struct {
	Itens     []Audiencia `json:"itens"`
	Total     int64       `json:"total"`
	Pagina    int32       `json:"pagina"`
	PorPagina int32       `json:"porPagina"`
}

// Listar devolve as audiências do tenant em ordem de data, com preparo e semáforo (cenários 8 a 11).
func Listar(ctx context.Context, b Banco, tenantID pgtype.UUID, f db.ListarAudienciasParams, pagina int32) (Pagina, error) {
	f.TenantID, f.Deslocamento = tenantID, (pagina-1)*f.Limite
	linhas, err := db.New(b).ListarAudiencias(ctx, f)
	if err != nil {
		return Pagina{}, fmt.Errorf("listar audiências: %w", err)
	}
	agora := time.Now()
	p := Pagina{Itens: make([]Audiencia, 0, len(linhas)), Pagina: pagina, PorPagina: f.Limite}
	for _, l := range linhas {
		p.Total = l.Total
		p.Itens = append(p.Itens, linha{
			ID: l.ID, ClienteID: l.ClienteID, ProcessoID: l.ProcessoID, AdvogadoID: l.AdvogadoID, ColaboradorID: l.ColaboradorID,
			ClienteNome: l.ClienteNome, Tipo: l.Tipo, Status: l.Status, NumeroManual: l.NumeroProcessoManual,
			NumeroCnj: l.ProcessoNumeroCnj, Local: l.Local, Link: l.Link, Titulo: l.Titulo, AdvogadoNome: l.AdvogadoNome,
			ColaboradorNome: l.ColaboradorNome, DataHora: l.DataHora, DataHoraFim: l.DataHoraFim, TotalItens: l.TotalItens, ItensFeitos: l.ItensFeitos,
			TestemunhasPendentes: l.TestemunhasPendentes, ClienteCientePendente: l.ClienteCientePendente,
		}.audiencia(agora))
	}
	return p, nil
}

// AgendadasEntre devolve todas as agendadas de [de, ate) sem paginar, pela mesma consulta da tela (spec 110).
func AgendadasEntre(ctx context.Context, b Banco, tenantID pgtype.UUID, de, ate time.Time) ([]Audiencia, error) {
	p, err := Listar(ctx, b, tenantID, db.ListarAudienciasParams{Status: textoOuNulo("agendada"), De: emTS(de), Ate: emTS(ate),
		Limite: math.MaxInt32}, 1)
	return p.Itens, err
}

// DoCliente devolve todas as audiências de uma pasta em ordem de data, pela mesma consulta da tela (spec 115, item 14b).
func DoCliente(ctx context.Context, b Banco, tenantID, cliente pgtype.UUID) ([]Audiencia, error) {
	p, err := Listar(ctx, b, tenantID, db.ListarAudienciasParams{ClienteID: cliente, Limite: math.MaxInt32}, 1)
	return p.Itens, err
}

// filtrosDaURL lê a query string; valor fora do contrato devolve false (400).
func filtrosDaURL(r *http.Request) (db.ListarAudienciasParams, int32, bool) {
	q := r.URL.Query()
	f := db.ListarAudienciasParams{Tipo: textoOuNulo(q.Get("tipo")), Status: textoOuNulo(q.Get("status")),
		Busca: textoOuNulo(strings.TrimSpace(q.Get("busca"))), Limite: porPaginaMax}
	pagina := int32(1)
	ok := utf8.RuneCountInString(f.Busca.String) <= buscaMax && len(f.Tipo.String) <= 60 &&
		(!f.Status.Valid || status[f.Status.String])
	ok = ok && (q.Get("advogado") == "" || f.AdvogadoID.Scan(q.Get("advogado")) == nil)
	ok = ok && (q.Get("clienteId") == "" || f.ClienteID.Scan(q.Get("clienteId")) == nil)
	ok = ok && booleano(q.Get("proximas"), true, &f.Proximas) && booleano(q.Get("pendencias"), false, &f.Pendencias)
	ok = ok && instante(q.Get("de"), &f.De) && instante(q.Get("ate"), &f.Ate)
	return f, pagina, ok && inteiro(q.Get("pagina"), 1<<20, &pagina) && inteiro(q.Get("porPagina"), porPaginaMax, &f.Limite)
}

// tipoExiste aceita no filtro a chave da lista tipo_audiencia, ligada ou não (a desligada ainda tem audiências).
func tipoExiste(ctx context.Context, b Banco, tenant pgtype.UUID, tipo pgtype.Text) (bool, error) {
	if !tipo.Valid {
		return true, nil
	}
	opcoes, err := listas.Listar(ctx, b, tenant, "tipo_audiencia")
	if err != nil {
		return false, fmt.Errorf("ler tipos de audiência: %w", err)
	}
	for _, o := range opcoes {
		if o.Chave == tipo.String {
			return true, nil
		}
	}
	return false, nil
}

func booleano(s string, padrao bool, destino *bool) bool {
	if s == "" {
		*destino = padrao
		return true
	}
	v, err := strconv.ParseBool(s)
	*destino = v
	return err == nil
}

func instante(s string, destino *pgtype.Timestamptz) bool {
	if s == "" {
		return true
	}
	t, err := time.Parse(time.RFC3339, s)
	*destino = pgtype.Timestamptz{Time: t, Valid: err == nil}
	return err == nil
}

// inteiro lê o número entre 1 e maximo; vazio mantém o padrão.
func inteiro(s string, maximo int32, destino *int32) bool {
	if s == "" {
		return true
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil || n < 1 || n > int64(maximo) {
		return false
	}
	*destino = int32(n)
	return true
}

func listarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, pagina, ok := filtrosDaURL(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Filtros das audiências inválidos")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		existe, err := tipoExiste(r.Context(), b, tenant, f.Tipo)
		if err != nil {
			falhar(w, r, "tipos de audiência", err)
			return
		}
		if !existe {
			sessao.Problema(w, http.StatusBadRequest, "Filtros das audiências inválidos")
			return
		}
		p, err := Listar(r.Context(), b, tenant, f, pagina)
		if err != nil {
			falhar(w, r, "listar audiências", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
