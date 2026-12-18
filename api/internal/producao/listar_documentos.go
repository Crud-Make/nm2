package producao

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// FiltrosDocumentos são os da URL; Tipo vazio = as duas abas. AudienciaID lista os da aba Documentos da audiência.
// Categoria é a aba da spec 090; AutorID nulo = de todos ("meus" põe o usuário da sessão).
type FiltrosDocumentos struct {
	Tipo, Categoria        string
	AutorID                pgtype.UUID
	ClienteID, AudienciaID pgtype.UUID
	Cursor                 string
	PorPagina              int32
}

// PaginaDocumentos é a resposta da lista; ProximoCursor vazio na última página.
type PaginaDocumentos struct {
	Itens         []Documento `json:"itens"`
	ProximoCursor string      `json:"proximoCursor,omitempty"`
}

// ListarDocumentos devolve os recentes por atualização, sem o conteúdo (spec 034, cenário 7).
func ListarDocumentos(ctx context.Context, b Banco, tenantID pgtype.UUID, f FiltrosDocumentos) (PaginaDocumentos, error) {
	em, id, err := posicao(f.Cursor)
	if err != nil {
		return PaginaDocumentos{}, err
	}
	linhas, err := db.New(b).ListarDocumentos(ctx, db.ListarDocumentosParams{
		TenantID: tenantID, Tipo: textoOuNulo(f.Tipo), Categoria: textoOuNulo(f.Categoria), AutorID: f.AutorID, ClienteID: f.ClienteID, AudienciaID: f.AudienciaID,
		CursorAtualizadoEm: em, CursorID: id, Limite: f.PorPagina + 1,
	})
	if err != nil {
		return PaginaDocumentos{}, fmt.Errorf("listar documentos: %w", err)
	}
	p := PaginaDocumentos{Itens: make([]Documento, 0, len(linhas))}
	for i, l := range linhas {
		if int32(i) == f.PorPagina {
			ultimo := linhas[i-1]
			p.ProximoCursor = novoCursor(ultimo.AtualizadoEm.Time, ultimo.ID)
			break
		}
		d := Documento{
			ID: l.ID.String(), ModeloID: idOuVazio(l.ModeloID), Tipo: l.Tipo, Nome: l.Nome, Status: l.Status,
			Versao: l.Versao, MovimentacaoID: idOuVazio(l.MovimentacaoID), AudienciaID: idOuVazio(l.AudienciaID),
			Categoria: l.Categoria, TipoDocumento: l.TipoDocumento.String, Area: l.Area.String, Origem: l.Origem,
			CriadoEm: l.CriadoEm.Time, AtualizadoEm: l.AtualizadoEm.Time,
		}
		ligacoes(&d, l.ClienteID, l.ClienteNome, l.ProcessoID, l.ProcessoNumero)
		autoria(&d, l.AutorID, l.AutorNome)
		p.Itens = append(p.Itens, d)
	}
	return p, nil
}

// filtrosDaURL confere tipo, cliente e página; false = 400.
func filtrosDaURL(r *http.Request) (FiltrosDocumentos, bool) {
	u := r.URL.Query()
	f := FiltrosDocumentos{Tipo: u.Get("tipo"), Categoria: u.Get("categoria"), Cursor: u.Get("cursor"), PorPagina: 20}
	if (f.Tipo != "" && !tipos[f.Tipo]) || (f.Categoria != "" && !categorias[f.Categoria]) || len(f.Cursor) > 200 || !uuidOpcional(u.Get("clienteId"), &f.ClienteID) ||
		!uuidOpcional(u.Get("audienciaId"), &f.AudienciaID) {
		return f, false
	}
	switch u.Get("meus") {
	case "", "false":
	case "true":
		f.AutorID = identidade(r).UsuarioID
	default:
		return f, false
	}
	if s := u.Get("porPagina"); s != "" {
		n, err := strconv.ParseInt(s, 10, 32)
		if err != nil || n < 1 || n > 50 {
			return f, false
		}
		f.PorPagina = int32(n)
	}
	return f, true
}

func listarDocumentosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := filtrosDaURL(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Filtros inválidos")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := ListarDocumentos(r.Context(), b, tenant, f)
		switch {
		case errors.Is(err, ErrCursorInvalido):
			sessao.Problema(w, http.StatusBadRequest, "Cursor inválido")
		case err != nil:
			falhar(w, r, "listar documentos", err)
		default:
			responder(w, http.StatusOK, p)
		}
	}
}
