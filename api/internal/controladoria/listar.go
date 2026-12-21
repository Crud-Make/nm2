package controladoria

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Página da carteira: 12 como a tela do NM ONE, até 50 (x-limites).
const (
	porPaginaPadrao = 12
	porPaginaMax    = 50
	buscaMax        = 100
)

// Filtros são os filtros da carteira; zero = sem filtro (cenários 4 a 6).
type Filtros struct {
	Busca, Area, Status  string
	Advogado, Estagiario pgtype.UUID
	Grupo                pgtype.UUID // spec 092
	SomenteAtivas        bool
	ComAudiencia         bool
	ComPrazoFatal        bool
	ComDocumentoPendente bool
	FinalizadasSemana    bool // spec 087
	PrecisamAtencao      bool // spec 087
	OrdemCriacao         bool // spec 087: mais nova primeiro
	Pagina, PorPagina    int32
}

// Pagina é uma página da carteira com o total que passa nos filtros.
type Pagina struct {
	Itens     []ClienteDaCarteira `json:"itens"`
	Total     int64               `json:"total"`
	Pagina    int32               `json:"pagina"`
	PorPagina int32               `json:"porPagina"`
}

// Listar devolve a carteira do tenant em ordem de nome ou de criação (spec 087), sem as pastas arquivadas (cenários 1, 2 e 14; spec 071, cenários 2 e 3).
func Listar(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtros) (Pagina, error) {
	linhas, err := db.New(b).ListarClientes(ctx, db.ListarClientesParams{
		TenantID: tenantID, Area: textoOuNulo(f.Area), Status: textoOuNulo(f.Status), AdvogadoID: f.Advogado,
		EstagiarioID: f.Estagiario, GrupoID: f.Grupo, SomenteAtivas: f.SomenteAtivas,
		ComAudiencia: f.ComAudiencia, ComPrazoFatal: f.ComPrazoFatal, ComDocumentoPendente: f.ComDocumentoPendente, Busca: textoOuNulo(termoDeBusca(f.Busca)),
		FinalizadasSemana: f.FinalizadasSemana, PrecisamAtencao: f.PrecisamAtencao, OrdemCriacao: f.OrdemCriacao,
		Limite: f.PorPagina, Deslocamento: (f.Pagina - 1) * f.PorPagina,
	})
	if err != nil {
		return Pagina{}, fmt.Errorf("listar clientes: %w", err)
	}
	p := Pagina{Itens: make([]ClienteDaCarteira, 0, len(linhas)), Pagina: f.Pagina, PorPagina: f.PorPagina}
	for _, l := range linhas {
		p.Total = l.Total
		p.Itens = append(p.Itens, ClienteDaCarteira{
			ID: l.ID.String(), Nome: l.Nome, CpfCnpj: l.CpfCnpj.String, Area: l.Area.String, Status: l.Status, Cor: l.Cor.String, GrupoID: uuidOuVazio(l.GrupoID),
			Advogado: responsavel(l.AdvogadoID, l.AdvogadoNome.String), Processos: l.Processos,
			Estagiario:       responsavel(l.EstagiarioID, l.EstagiarioNome.String),
			Barema:           progresso(l.BaremaRecebidos, l.BaremaTotal),
			AudienciaMarcada: l.AudienciaMarcada, PrazoFatal: l.PrazoFatal, AtualizadoEm: l.AtualizadoEm.Time,
			ProcessamentoAutorizado: l.ProcessamentoAutorizado,
		})
	}
	return p, nil
}

// termoDeBusca tira a pontuação de um CPF/CNPJ digitado, porque cpf_cnpj fica gravado só com dígitos.
func termoDeBusca(s string) string {
	s = strings.TrimSpace(s)
	if strings.Trim(s, "0123456789.-/ ") != "" {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// focos liga cada número do topo clicado (foco) ao filtro; "" = sem foco.
var focos = map[string]func(*Filtros){
	"":            nil,
	"ativas":      func(f *Filtros) { f.SomenteAtivas = true },
	"audiencia":   func(f *Filtros) { f.ComAudiencia = true },
	"prazo":       func(f *Filtros) { f.ComPrazoFatal = true },
	"documentos":  func(f *Filtros) { f.ComDocumentoPendente = true },
	"finalizadas": func(f *Filtros) { f.FinalizadasSemana = true },
	"atencao":     func(f *Filtros) { f.PrecisamAtencao = true },
}

// filtrosDaURL lê a query string; valor fora do contrato devolve false (400).
func filtrosDaURL(r *http.Request) (Filtros, bool) {
	q := r.URL.Query()
	f := Filtros{Busca: q.Get("busca"), Area: q.Get("area"), Status: q.Get("status"), Pagina: 1, PorPagina: porPaginaPadrao}
	ok := utf8.RuneCountInString(f.Busca) <= buscaMax && (f.Area == "" || areaFormato(f.Area)) && (f.Status == "" || status[f.Status])
	ok = ok && uuidOpcional(q.Get("advogado"), &f.Advogado) && uuidOpcional(q.Get("estagiario"), &f.Estagiario) &&
		uuidOpcional(q.Get("grupo"), &f.Grupo)
	marcar, focoOK := focos[q.Get("foco")]
	ordem := q.Get("ordem")
	ok = ok && focoOK && (ordem == "" || ordem == "nome" || ordem == "criacao")
	if marcar != nil {
		marcar(&f)
	}
	f.OrdemCriacao = ordem == "criacao"
	return f, ok && inteiro(q.Get("pagina"), 1, 1<<20, &f.Pagina) && inteiro(q.Get("porPagina"), 1, porPaginaMax, &f.PorPagina)
}

// uuidOuVazio devolve "" para o uuid nulo (campo omitido no JSON).
func uuidOuVazio(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return u.String()
}

func uuidOpcional(s string, destino *pgtype.UUID) bool {
	return s == "" || destino.Scan(s) == nil
}

// inteiro lê o número entre minimo e maximo; vazio mantém o padrão.
func inteiro(s string, minimo, maximo int32, destino *int32) bool {
	if s == "" {
		return true
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil || n < int64(minimo) || n > int64(maximo) {
		return false
	}
	*destino = int32(n)
	return true
}

func listarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := filtrosDaURL(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Filtros da carteira inválidos")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := Listar(r.Context(), b, tenant, f)
		if err != nil {
			falhar(w, r, "listar clientes", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
