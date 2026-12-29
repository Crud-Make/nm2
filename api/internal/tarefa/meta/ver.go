package meta

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// maxListaMetas é o lista-max do listarMetas.
const maxListaMetas = 200

// FiltroMetas são os filtros do listarMetas.
type FiltroMetas struct {
	PastaID    pgtype.UUID
	SemPasta   bool
	Arquivadas bool
}

// metaVisivel lê a meta pela regra da privada (quem não vê = ErrMetaNaoEncontrada) e diz se a pessoa é dona ou criou.
func metaVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarMetaRow, error) {
	m, err := q.BuscarMeta(ctx, db.BuscarMetaParams{
		TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID, VeMetasPrivadas: tarefa.VeMetasPrivadas(quem),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return m, ErrMetaNaoEncontrada
	}
	if err != nil {
		return m, fmt.Errorf("buscar meta: %w", err)
	}
	return m, nil
}

// metaParaMexer é a metaVisivel com a regra de quem edita (403).
func metaParaMexer(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarMetaRow, error) {
	m, err := metaVisivel(ctx, q, quem, id)
	if err == nil && !mexeNaMeta(quem, m.DoUsuario) {
		return m, ErrSoDonoDaMeta
	}
	return m, err
}

// VerMeta devolve a meta com os alvos, o progresso e o histórico de cada alvo.
func VerMeta(ctx context.Context, b tarefa.Banco, d tarefa.Donos, quem sessao.Identidade, id pgtype.UUID) (tarefa.Meta, error) {
	m, err := metaVisivel(ctx, db.New(b), quem, id)
	if err != nil {
		return tarefa.Meta{}, err
	}
	ms, err := tarefa.MontarMetas(ctx, b, d, quem, []db.Meta{m.Meta}, true)
	if err != nil {
		return tarefa.Meta{}, err
	}
	return ms[0], nil
}

// ListarMetas devolve as metas que a pessoa vê, até 200, com os alvos e o progresso (sem o histórico).
func ListarMetas(ctx context.Context, b tarefa.Banco, d tarefa.Donos, quem sessao.Identidade, f FiltroMetas) ([]tarefa.Meta, error) {
	linhas, err := db.New(b).ListarMetas(ctx, db.ListarMetasParams{
		TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, VeMetasPrivadas: tarefa.VeMetasPrivadas(quem),
		PastaID: f.PastaID, SemPasta: f.SemPasta, Arquivadas: pgtype.Bool{Bool: f.Arquivadas, Valid: true}, Limite: maxListaMetas,
	})
	if err != nil {
		return nil, fmt.Errorf("listar metas: %w", err)
	}
	ms := make([]db.Meta, 0, len(linhas))
	for _, l := range linhas {
		ms = append(ms, l.Meta)
	}
	return tarefa.MontarMetas(ctx, b, d, quem, ms, false)
}

// filtroMetasDe lê pastaId, semPasta e arquivadas; formato errado ou pastaId com semPasta é 400.
func filtroMetasDe(r *http.Request) (FiltroMetas, bool) {
	var f FiltroMetas
	q := r.URL.Query()
	if v := q.Get("pastaId"); v != "" && f.PastaID.Scan(v) != nil {
		return f, false
	}
	var ok bool
	if f.SemPasta, ok = booleanoDaQuery(q.Get("semPasta")); !ok || (f.SemPasta && f.PastaID.Valid) {
		return f, false
	}
	f.Arquivadas, ok = booleanoDaQuery(q.Get("arquivadas"))
	return f, ok
}

func booleanoDaQuery(v string) (bool, bool) {
	switch v {
	case "", "false":
		return false, true
	case "true":
		return true, true
	}
	return false, false
}

func listarMetasHTTP(b tarefa.Banco, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := filtroMetasDe(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Filtro inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ms, err := ListarMetas(r.Context(), b, d, quem, f)
		responderMeta(w, r, "listar metas", http.StatusOK, map[string]any{"itens": ms}, err)
	}
}

func verMetaHTTP(b tarefa.Banco, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloMetaSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		m, err := VerMeta(r.Context(), b, d, quem, id)
		responderMeta(w, r, "ver meta", http.StatusOK, m, err)
	}
}
