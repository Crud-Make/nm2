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

// porPagina é o lista-max do contrato (cenário 4).
const porPagina = 50

// Pagina é uma página da lista com o total que passa nos filtros.
type Pagina struct {
	Itens []Tarefa `json:"itens"`
	Total int64    `json:"total"`
}

// Listar filtra no servidor, fatais primeiro e depois por prazo (cenários 3 e 4).
func Listar(ctx context.Context, b Banco, tenant pgtype.UUID, f db.ListarTarefasParams, pagina int32) (Pagina, error) {
	f.TenantID, f.Limite, f.Deslocamento = tenant, porPagina, (pagina-1)*porPagina
	linhas, err := db.New(b).ListarTarefas(ctx, f)
	if err != nil {
		return Pagina{}, fmt.Errorf("listar tarefas: %w", err)
	}
	p := Pagina{Itens: make([]Tarefa, 0, len(linhas))}
	for _, l := range linhas {
		p.Total = l.Total
		p.Itens = append(p.Itens, tarefaDe(db.BuscarTarefaRow{
			TenantID: l.TenantID, ID: l.ID, Descricao: l.Descricao, ResponsavelID: l.ResponsavelID, Prioridade: l.Prioridade,
			Prazo: l.Prazo, Status: l.Status, PrecisaAjuda: l.PrecisaAjuda, ClienteID: l.ClienteID, ProcessoID: l.ProcessoID,
			AudienciaID: l.AudienciaID, MovimentacaoID: l.MovimentacaoID, Origem: l.Origem, Motivo: l.Motivo,
			ChaveOrigem: l.ChaveOrigem, CriadaPor: l.CriadaPor, ConcluidaPor: l.ConcluidaPor, ConcluidaEm: l.ConcluidaEm,
			CriadaEm: l.CriadaEm, AtualizadaEm: l.AtualizadaEm, ResponsavelNome: l.ResponsavelNome,
			ConcluidaPorNome: l.ConcluidaPorNome, Fatal: l.Fatal,
		}))
	}
	return p, nil
}

// filtrosDaURL lê a query string; responsavel=eu é o usuário da sessão; valor fora do contrato devolve false (400).
func filtrosDaURL(r *http.Request, eu pgtype.UUID) (db.ListarTarefasParams, int32, bool) {
	q := r.URL.Query()
	var f db.ListarTarefasParams
	ok := uuidDaURL(q.Get("clienteId"), &f.ClienteID) && uuidDaURL(q.Get("processoId"), &f.ProcessoID) &&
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
	pagina := int64(1)
	if s := q.Get("pagina"); s != "" {
		var err error
		pagina, err = strconv.ParseInt(s, 10, 32)
		ok = ok && err == nil && pagina >= 1 && pagina <= 1<<20
	}
	return f, int32(pagina), ok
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
		p, err := Listar(r.Context(), b, quem.TenantID, f, pagina)
		if err != nil {
			falhar(w, r, "listar tarefas", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
