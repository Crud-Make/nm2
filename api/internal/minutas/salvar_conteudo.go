package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Salvar grava o conteúdo como versão nova; versaoBase velha ou minuta fora de pronta dá ErrVersaoVelha.
func (m *Modulo) Salvar(ctx context.Context, tenant, usuario, id pgtype.UUID, conteudo json.RawMessage, versaoBase int32) (Minuta, error) {
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		numero, err := q.AvancarVersao(ctx, db.AvancarVersaoParams{TenantID: tenant, ID: id, VersaoBase: versaoBase})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVersaoVelha
		}
		if err != nil {
			return fmt.Errorf("avançar versão: %w", err)
		}
		_, err = q.InserirVersao(ctx, db.InserirVersaoParams{TenantID: tenant, MinutaID: id, Numero: numero, Conteudo: conteudo, CriadaPor: usuario})
		if err != nil {
			return fmt.Errorf("gravar versão: %w", err)
		}
		return nil
	})
	if errors.Is(err, ErrVersaoVelha) {
		// A minuta de outro tenant também não avança: 404 antes do 409.
		if _, errAchar := m.achar(ctx, tenant, id); errAchar != nil {
			return Minuta{}, errAchar
		}
	}
	if err != nil {
		return Minuta{}, err
	}
	return m.Ver(ctx, tenant, id)
}

func (m *Modulo) salvarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		Conteudo   json.RawMessage `json:"conteudo"`
		VersaoBase int32           `json:"versaoBase"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	if c.VersaoBase < 1 || !documentoValido(c.Conteudo) {
		sessao.Problema(w, http.StatusBadRequest, "conteudo ou versaoBase invalido")
		return
	}
	who := identidade(r)
	mi, err := m.Salvar(r.Context(), who.TenantID, who.UsuarioID, id, c.Conteudo, c.VersaoBase)
	if err != nil {
		responderErro(w, r, "salvar minuta", err)
		return
	}
	responder(w, http.StatusOK, mi)
}

// documentoValido decodifica no formato do TipTap que o .docx lê: o que passa aqui nunca quebra a exportação.
func documentoValido(b json.RawMessage) bool {
	var doc No
	return json.Unmarshal(b, &doc) == nil && doc.Type == "doc" && conhecido(doc)
}
