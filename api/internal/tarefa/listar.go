package tarefa

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// porPagina é o lista-max do contrato (cenário 4).
const porPagina = 50

// Pagina é uma página da lista com o total que passa nos filtros.
type Pagina struct {
	Itens []Tarefa `json:"itens"`
	Total int64    `json:"total"`
}

// Filtros da lista (GET /v1/tarefas e ferramenta listar_tarefas); campo inválido (Valid false) não filtra.
type Filtros struct {
	ResponsavelID, ClienteID, ContatoID, ProcessoID, AudienciaID pgtype.UUID
	Status, Tipo                                                 pgtype.Text
	Fatal                                                        pgtype.Bool
	De, Ate                                                      pgtype.Timestamptz
}

// StatusValido diz se o status está no contrato.
func StatusValido(s string) bool { return statusValidos[s] }

// Listar filtra no servidor, fatais primeiro e depois por prazo (cenários 3 e 4); a tarefa de espaço privado sem
// acesso não aparece (055-A1).
func Listar(ctx context.Context, b Banco, quem sessao.Identidade, fl Filtros, pagina int32) (Pagina, error) {
	tenant, ve := quem.TenantID, podeVerPrivado(quem.Papel)
	f := db.ListarTarefasParams{TenantID: tenant, ResponsavelID: fl.ResponsavelID, Status: fl.Status, ClienteID: fl.ClienteID, ContatoID: fl.ContatoID,
		ProcessoID: fl.ProcessoID, AudienciaID: fl.AudienciaID, Fatal: fl.Fatal, Tipo: fl.Tipo, De: fl.De, Ate: fl.Ate,
		VePrivado: ve, UsuarioID: quem.UsuarioID, Limite: porPagina, Deslocamento: (pagina - 1) * porPagina}
	q := db.New(b)
	total, err := q.ContarTarefas(ctx, db.ContarTarefasParams{TenantID: tenant, ResponsavelID: f.ResponsavelID, Status: f.Status,
		ClienteID: f.ClienteID, ContatoID: f.ContatoID, ProcessoID: f.ProcessoID, AudienciaID: f.AudienciaID, Fatal: f.Fatal, Tipo: f.Tipo, De: f.De, Ate: f.Ate,
		VePrivado: ve, UsuarioID: quem.UsuarioID})
	if err != nil {
		return Pagina{}, fmt.Errorf("contar tarefas: %w", err)
	}
	linhas, err := q.ListarTarefas(ctx, f)
	if err != nil {
		return Pagina{}, fmt.Errorf("listar tarefas: %w", err)
	}
	p := Pagina{Itens: make([]Tarefa, 0, len(linhas)), Total: total}
	for _, l := range linhas {
		p.Itens = append(p.Itens, tarefaDe(db.BuscarTarefaRow(l)))
	}
	if err := completar(ctx, b, tenant, p.Itens); err != nil {
		return Pagina{}, err
	}
	return p, nil
}

// filtrosDaURL lê a query string; responsavel=eu é o usuário da sessão; valor fora do contrato devolve false (400).
func filtrosDaURL(r *http.Request, eu pgtype.UUID) (Filtros, int32, bool) {
	q := r.URL.Query()
	var f Filtros
	ok := uuidDaURL(q.Get("clienteId"), &f.ClienteID) && uuidDaURL(q.Get("contatoId"), &f.ContatoID) && uuidDaURL(q.Get("processoId"), &f.ProcessoID) &&
		uuidDaURL(q.Get("audienciaId"), &f.AudienciaID)
	if resp := q.Get("responsavel"); resp == "eu" {
		f.ResponsavelID = eu
	} else {
		ok = ok && uuidDaURL(resp, &f.ResponsavelID)
	}
	if s := q.Get("status"); s != "" {
		f.Status, ok = pgtype.Text{String: s, Valid: true}, ok && statusValidos[s]
	}
	if s := q.Get("fatal"); s != "" {
		v, err := strconv.ParseBool(s)
		f.Fatal, ok = pgtype.Bool{Bool: v, Valid: true}, ok && err == nil
	}
	ok = ok && agendaDaURL(q, &f)
	pagina := int64(1)
	if s := q.Get("pagina"); s != "" {
		var err error
		pagina, err = strconv.ParseInt(s, 10, 32)
		ok = ok && err == nil && pagina >= 1 && pagina <= 1<<20
	}
	return f, int32(pagina), ok
}

// agendaDaURL lê o período e o tipo da agenda (spec 051-A); valor fora do contrato devolve false.
func agendaDaURL(q url.Values, f *Filtros) bool {
	ok := periodoDaURL(q.Get("de"), &f.De) && periodoDaURL(q.Get("ate"), &f.Ate)
	if s := q.Get("tipo"); s != "" {
		f.Tipo, ok = pgtype.Text{String: s, Valid: true}, ok && tiposDeEvento[s]
	}
	return ok
}

// periodoDaURL lê de/ate (date-time) do período da agenda; vazio não filtra.
func periodoDaURL(s string, destino *pgtype.Timestamptz) bool {
	return s == "" || prazoDe(s, destino)
}

func uuidDaURL(s string, destino *pgtype.UUID) bool {
	return s == "" || destino.Scan(s) == nil
}

func listarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		f, pagina, ok := filtrosDaURL(r, quem.UsuarioID)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Filtros das tarefas inválidos")
			return
		}
		p, err := Listar(r.Context(), b, quem, f, pagina)
		if err != nil {
			falhar(w, r, "listar tarefas", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
