package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrPendenciaTipo é o tipo fora da lista da spec 077 ou o texto vazio.
var ErrPendenciaTipo = errors.New("pendência inválida")

var tiposPendencia = map[string]bool{"sem_processo": true, "divergencia": true, "falta_documento": true, "outro": true, "cliente_novo": true}

// Pendencia é o que a importação ou o Caco não conseguiram ligar (spec 077, item 5).
type Pendencia struct {
	ID           string `json:"id"`
	Tipo         string `json:"tipo"`
	Texto        string `json:"texto"`
	Origem       string `json:"origem"`
	CriadaEm     string `json:"criadaEm"`
	ResolvidaEm  string `json:"resolvidaEm,omitempty"`
	ResolvidaPor string `json:"resolvidaPor,omitempty"`
}

// RegistrarPendencia abre uma pendência na pasta; o mesmo tipo e texto devolve a existente (chave).
func RegistrarPendencia(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, a Autor, tipo, texto string) (pgtype.UUID, error) {
	if !tiposPendencia[tipo] || texto == "" {
		return pgtype.UUID{}, ErrPendenciaTipo
	}
	chave := pgtype.Text{String: tipo + ":" + texto, Valid: true}
	p, err := db.New(b).InserirPendencia(ctx, db.InserirPendenciaParams{TenantID: tenant, ClienteID: cliente, Tipo: tipo, Descricao: texto, Chave: chave})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("registrar pendencia: %w", err)
	}
	return p.ID, registrarHistorico(ctx, b, tenant, cliente, a, "pendencia_registrada", nil, map[string]string{"tipo": tipo, "texto": texto})
}

func listarPendenciasHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := pastaDoTenant(r.Context(), b, quem.TenantID, cliente); err != nil {
			falharAnexo(w, r, err)
			return
		}
		linhas, err := db.New(b).ListarPendencias(r.Context(), db.ListarPendenciasParams{TenantID: quem.TenantID, ClienteID: cliente})
		if err != nil {
			falhar(w, r, "listar pendencias", err)
			return
		}
		itens := make([]Pendencia, 0, len(linhas))
		for _, l := range linhas {
			p := Pendencia{ID: l.ID.String(), Tipo: l.Tipo, Texto: l.Descricao, Origem: "importacao", CriadaEm: l.CriadoEm.Time.Format(timeJSON)}
			if l.ResolvidaEm.Valid {
				p.ResolvidaEm = l.ResolvidaEm.Time.Format(timeJSON)
			}
			if l.ResolvidaPor.Valid {
				p.ResolvidaPor = l.ResolvidaPor.String()
			}
			itens = append(itens, p)
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}

const timeJSON = "2006-01-02T15:04:05.999999Z07:00"

func resolverPendenciaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		var pid pgtype.UUID
		if pid.Scan(r.PathValue("pid")) != nil {
			sessao.Problema(w, http.StatusNotFound, "pendência não encontrada")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, err := db.New(b).ResolverPendencia(r.Context(), db.ResolverPendenciaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ClienteID: cliente, ID: pid})
		if err != nil {
			falhar(w, r, "resolver pendencia", err)
			return
		}
		if n == 0 { // pasta de outro escritório é 404; pendência já resolvida segue 204
			if _, err := db.New(b).BuscarCliente(r.Context(), db.BuscarClienteParams{TenantID: quem.TenantID, ID: cliente}); errors.Is(err, pgx.ErrNoRows) {
				sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
				return
			} else if err != nil {
				falhar(w, r, "resolver pendencia", err)
				return
			}
		}
		if n > 0 {
			if err := registrarHistorico(r.Context(), b, quem.TenantID, cliente, Autor{UsuarioID: quem.UsuarioID}, "pendencia_resolvida", nil, map[string]string{"id": pid.String()}); err != nil {
				falhar(w, r, "resolver pendencia", err)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent) // 0 linhas: já resolvida ou alheia; repetir é 204 pelo contrato
	}
}
