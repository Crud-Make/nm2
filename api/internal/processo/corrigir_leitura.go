package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// TiposLeitura é a lista fechada do tipo da movimentação (spec 026, cenário 25).
var TiposLeitura = []string{"decisao", "despacho", "sentenca", "acordao", "audiencia_marcada", "intimacao", "juntada", "outro"}

// Correcao é o que a equipe escreve por cima da leitura do agente.
type Correcao struct {
	Tipo          string
	ResumoEquipe  string
	ResumoCliente string
	EditadaPor    pgtype.UUID
}

// CorrigirLeitura grava a leitura da equipe, que vence a do agente: nova leitura não a sobrescreve (cenário 29).
func CorrigirLeitura(ctx context.Context, b Banco, tenantID, movimentacaoID pgtype.UUID, c Correcao) (Movimentacao, error) {
	_, err := db.New(b).CorrigirLeitura(ctx, db.CorrigirLeituraParams{
		Tipo: textoOuNulo(c.Tipo), ResumoEquipe: pgtype.Text{String: c.ResumoEquipe, Valid: true},
		ResumoCliente: pgtype.Text{String: c.ResumoCliente, Valid: true}, EditadaPor: c.EditadaPor,
		TenantID: tenantID, MovimentacaoID: movimentacaoID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Movimentacao{}, ErrNaoEncontrada
	}
	if err != nil {
		return Movimentacao{}, fmt.Errorf("corrigir leitura: %w", err)
	}
	return VerMovimentacao(ctx, b, tenantID, movimentacaoID)
}

func (c Correcao) valida() bool {
	return slices.Contains(TiposLeitura, c.Tipo) && utf8.RuneCountInString(c.ResumoEquipe) <= 2000 &&
		utf8.RuneCountInString(c.ResumoCliente) <= 1000
}

func corrigirLeituraHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := movimentacaoDaRota(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Tipo          string `json:"tipo"`
			ResumoEquipe  string `json:"resumoEquipe"`
			ResumoCliente string `json:"resumoCliente"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, "Leitura inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		correcao := Correcao{Tipo: c.Tipo, ResumoEquipe: c.ResumoEquipe, ResumoCliente: c.ResumoCliente, EditadaPor: quem.UsuarioID}
		if !correcao.valida() {
			sessao.Problema(w, http.StatusBadRequest, "Leitura inválida: confira o tipo e o tamanho dos resumos")
			return
		}
		m, err := CorrigirLeitura(r.Context(), b, quem.TenantID, id, correcao)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Movimentação não encontrada")
			return
		}
		if err != nil {
			falhar(w, r, "corrigir leitura", err)
			return
		}
		responder(w, m.paraJSON())
	}
}
