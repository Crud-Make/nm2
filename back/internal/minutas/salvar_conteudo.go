package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Salvar grava o conteúdo como versão nova; versaoBase velha ou minuta fora de pronta dá ErrVersaoVelha.
// De outro tenant ou sigilosa alheia dá ErrNaoEncontrada antes do 409.
func (m *Modulo) Salvar(ctx context.Context, quem Quem, id pgtype.UUID, conteudo json.RawMessage, versaoBase int32) (Minuta, error) {
	tenant := quem.TenantID
	if _, err := m.acharDocumento(ctx, quem, id); err != nil {
		return Minuta{}, err
	}
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		numero, err := q.AvancarVersao(ctx, db.AvancarVersaoParams{TenantID: tenant, ID: id, VersaoBase: versaoBase})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVersaoVelha
		}
		if err != nil {
			return fmt.Errorf("avançar versão: %w", err)
		}
		_, err = q.InserirVersao(ctx, db.InserirVersaoParams{TenantID: tenant, MinutaID: id, Numero: numero, Conteudo: conteudo, CriadaPor: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("gravar versão: %w", err)
		}
		return nil
	})
	if err != nil {
		return Minuta{}, err
	}
	return m.Ver(ctx, quem, id)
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
	mi, err := m.Salvar(r.Context(), quemDe(r), id, c.Conteudo, c.VersaoBase)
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
