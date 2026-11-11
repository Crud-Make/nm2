package conversa

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Limites da etiqueta, iguais aos do contrato e da tela (spec 012, item 9).
const (
	maxEtiquetas     = 20
	maxRunasEtiqueta = 40
)

// ErrEtiquetasInvalidas vira 400 na rota: etiqueta vazia, longa demais ou mais de 20.
var ErrEtiquetasInvalidas = errors.New("etiquetas inválidas")

// normalizarEtiquetas apara as pontas e tira a repetida ignorando maiúsculas, mantendo a primeira grafia.
func normalizarEtiquetas(brutas []string) ([]string, error) {
	if len(brutas) > maxEtiquetas {
		return nil, ErrEtiquetasInvalidas
	}
	limpas := make([]string, 0, len(brutas))
	for _, b := range brutas {
		e := strings.TrimSpace(b)
		if n := utf8.RuneCountInString(e); n < 1 || n > maxRunasEtiqueta {
			return nil, ErrEtiquetasInvalidas
		}
		if !slices.ContainsFunc(limpas, func(j string) bool { return strings.EqualFold(j, e) }) {
			limpas = append(limpas, e)
		}
	}
	return limpas, nil
}

// AvisoEtiquetasDefinidas avisa as outras telas do escritório que as etiquetas da conversa mudaram.
const AvisoEtiquetasDefinidas = "conversa.etiquetas_definidas.v1"

// DefinirEtiquetas troca a lista inteira da conversa e avisa na mesma transação, só quando a lista mudou:
// repetir a mesma lista dá o mesmo resultado e não avisa de novo. Conversa de outro tenant dá ErrNaoEncontrada.
func DefinirEtiquetas(ctx context.Context, b Transacional, tenantID, conversaID pgtype.UUID, brutas []string) ([]string, error) {
	etiquetas, err := normalizarEtiquetas(brutas)
	if err != nil {
		return nil, err
	}
	var r db.DefinirEtiquetasRow
	err = pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var e error
		r, e = q.DefinirEtiquetas(ctx, db.DefinirEtiquetasParams{Etiquetas: etiquetas, TenantID: tenantID, ID: conversaID})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if e != nil {
			return fmt.Errorf("definir etiquetas: %w", e)
		}
		if !r.Mudou {
			return nil
		}
		if err := avisarConversa(ctx, q, tenantID, conversaID, AvisoEtiquetasDefinidas); err != nil {
			return err
		}
		return publicarNaConversa(ctx, tx, tenantID, conversaID, eventoEtiquetasDefinidas)
	})
	if err != nil {
		return nil, err
	}
	return semNil(r.Etiquetas), nil
}

// ListarEtiquetasEmUso traz as etiquetas distintas das conversas do tenant, em ordem alfabética.
func ListarEtiquetasEmUso(ctx context.Context, b Banco, tenantID pgtype.UUID) ([]string, error) {
	etiquetas, err := db.New(b).ListarEtiquetasEmUso(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar etiquetas em uso: %w", err)
	}
	return semNil(etiquetas), nil
}

// semNil: o contrato pede [] e nunca null.
func semNil(es []string) []string {
	if es == nil {
		return []string{}
	}
	return es
}
