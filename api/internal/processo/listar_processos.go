package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// errFiltroInvalido vira 400 na lista.
var errFiltroInvalido = errors.New("filtro inválido")

// Filtro da lista de processos (spec 026); zero = sem filtro.
type Filtro struct {
	Situacao     string
	SoParados    bool
	ContatoID    pgtype.UUID
	ClienteID    pgtype.UUID // pasta da controladoria (spec 031-E)
	SoSemCliente bool
	Busca        string
	Depois       string
}

// PaginaProcessos traz a página e o cursor da próxima, vazio quando acabou.
type PaginaProcessos struct {
	Itens   []Processo
	Proximo string
}

// escaparLike tira o sentido de %, _ e \ no ILIKE: a pessoa procura o texto, não um padrão.
var escaparLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ligacoes não contam na busca pelo nome: "Maria da Silva" também é a "Maria Silva".
var ligacoes = []string{"de", "da", "do", "das", "dos", "e"}

func palavrasDoNome(busca string) []string {
	return slices.DeleteFunc(strings.Fields(busca), func(p string) bool { return slices.Contains(ligacoes, strings.ToLower(p)) })
}

// ListarProcessos pagina do cadastro mais novo ao mais velho; a busca casa parte do número, da parte contrária ou do
// nome do cliente (o do contato ou o da pasta).
func ListarProcessos(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro) (PaginaProcessos, error) {
	return listarProcessos(ctx, b, tenantID, f, porPagina)
}

func listarProcessos(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro, limite int32) (PaginaProcessos, error) {
	em, id, err := posicao(f.Depois)
	if err != nil {
		return PaginaProcessos{}, err
	}
	p := db.ListarProcessosParams{
		Hoje: diaPG(HojeSP(time.Now())), TenantID: tenantID, SoParados: f.SoParados, ContatoID: f.ContatoID,
		ClienteID:    f.ClienteID,
		SoSemCliente: f.SoSemCliente, CursorEm: em, CursorID: id, Limite: limite + 1, // a sobra diz se há próxima
		Situacao: pgtype.Text{String: f.Situacao, Valid: f.Situacao != ""},
		Busca:    pgtype.Text{String: escaparLike.Replace(f.Busca), Valid: f.Busca != ""},
		Palavras: palavrasDoNome(escaparLike.Replace(f.Busca)),
	}
	if d := strings.Map(soDigito, f.Busca); d != "" {
		p.Digitos = pgtype.Text{String: d, Valid: true}
	}
	linhas, err := db.New(b).ListarProcessos(ctx, p)
	if err != nil {
		return PaginaProcessos{}, fmt.Errorf("listar processos: %w", err)
	}
	var pg PaginaProcessos
	for i, l := range linhas {
		if i == int(limite) {
			anterior := linhas[i-1]
			pg.Proximo = novoCursor(anterior.CriadoEm.Time, anterior.ID)
			break
		}
		pg.Itens = append(pg.Itens, processoDe(db.VerProcessoRow(l)))
	}
	return pg, nomearProcessos(ctx, b, tenantID, pg.Itens)
}

func soDigito(r rune) rune {
	if r >= '0' && r <= '9' {
		return r
	}
	return -1
}

// filtroDaURL lê os filtros do contrato; valor fora dele é errFiltroInvalido.
func filtroDaURL(q url.Values) (Filtro, error) {
	f := Filtro{Situacao: q.Get("situacao"), Busca: strings.TrimSpace(q.Get("busca")), Depois: q.Get("depois")}
	if f.Situacao != "" && !situacaoValida(f.Situacao) || utf8.RuneCountInString(f.Busca) > 100 {
		return Filtro{}, errFiltroInvalido
	}
	var err error
	if f.SoParados, err = boolOuFalso(q.Get("parado")); err != nil {
		return Filtro{}, errFiltroInvalido
	}
	if f.SoSemCliente, err = boolOuFalso(q.Get("semCliente")); err != nil {
		return Filtro{}, errFiltroInvalido
	}
	if c := q.Get("contato"); c != "" && f.ContatoID.Scan(c) != nil {
		return Filtro{}, errFiltroInvalido
	}
	if c := q.Get("cliente"); c != "" && f.ClienteID.Scan(c) != nil {
		return Filtro{}, errFiltroInvalido
	}
	return f, nil
}

func boolOuFalso(v string) (bool, error) {
	if v == "" {
		return false, nil
	}
	return strconv.ParseBool(v)
}

func listarProcessosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := filtroDaURL(r.URL.Query())
		if err != nil {
			sessao.Problema(w, http.StatusBadRequest, "Filtro inválido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		pg, err := ListarProcessos(r.Context(), b, tenant, f)
		if errors.Is(err, ErrCursorInvalido) {
			sessao.Problema(w, http.StatusBadRequest, "Filtro inválido")
			return
		}
		if err != nil {
			falhar(w, r, "listar processos", err)
			return
		}
		itens := make([]processoJSON, len(pg.Itens))
		for i, p := range pg.Itens {
			itens[i] = p.paraJSON()
		}
		corpo := map[string]any{"itens": itens}
		if pg.Proximo != "" {
			corpo["proximo"] = pg.Proximo
		}
		responder(w, corpo)
	}
}
