package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Versao é uma versão do histórico; Conteudo só vem no GET de uma versão.
type Versao struct {
	Numero          int32           `json:"numero"`
	Conteudo        json.RawMessage `json:"conteudo,omitempty"`
	CriadaPorAgente bool            `json:"criadaPorAgente"`
	CriadaEm        time.Time       `json:"criadaEm"`
}

// ListarVersoes devolve o histórico, da mais nova para trás; de outro tenant dá ErrNaoEncontrada.
func (m *Modulo) ListarVersoes(ctx context.Context, tenant, id pgtype.UUID) ([]Versao, error) {
	if _, err := m.achar(ctx, tenant, id); err != nil {
		return nil, err
	}
	linhas, err := db.New(m.pool).ListarVersoes(ctx, db.ListarVersoesParams{TenantID: tenant, MinutaID: id})
	if err != nil {
		return nil, fmt.Errorf("listar versões: %w", err)
	}
	vs := make([]Versao, 0, len(linhas))
	for _, l := range linhas {
		vs = append(vs, Versao{Numero: l.Numero, CriadaPorAgente: !l.CriadaPor.Valid, CriadaEm: l.CriadaEm.Time})
	}
	return vs, nil
}

// VerVersao devolve uma versão com o conteúdo; de outro tenant ou número que não existe dá ErrNaoEncontrada.
func (m *Modulo) VerVersao(ctx context.Context, tenant, id pgtype.UUID, numero int32) (Versao, error) {
	v, err := db.New(m.pool).AcharVersao(ctx, db.AcharVersaoParams{TenantID: tenant, MinutaID: id, Numero: numero})
	if errors.Is(err, pgx.ErrNoRows) {
		return Versao{}, ErrNaoEncontrada
	}
	if err != nil {
		return Versao{}, fmt.Errorf("achar versão: %w", err)
	}
	return Versao{Numero: v.Numero, Conteudo: v.Conteudo, CriadaPorAgente: !v.CriadaPor.Valid, CriadaEm: v.CriadaEm.Time}, nil
}

func (m *Modulo) listarVersoesHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	vs, err := m.ListarVersoes(r.Context(), identidade(r).TenantID, id)
	if err != nil {
		responderErro(w, r, "listar versões", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": vs})
}

func (m *Modulo) verVersaoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	numero, err := strconv.ParseInt(r.PathValue("numero"), 10, 32)
	if err != nil || numero < 1 {
		sessao.Problema(w, http.StatusNotFound, "versao nao encontrada")
		return
	}
	v, err := m.VerVersao(r.Context(), identidade(r).TenantID, id, int32(numero))
	if err != nil {
		responderErro(w, r, "ver versão", err)
		return
	}
	responder(w, http.StatusOK, v)
}
