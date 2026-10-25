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

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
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

// DefinirEtiquetas troca a lista inteira da conversa; repetir a mesma lista dá o mesmo resultado.
// Conversa de outro tenant dá ErrNaoEncontrada.
func DefinirEtiquetas(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID, brutas []string) ([]string, error) {
	etiquetas, err := normalizarEtiquetas(brutas)
	if err != nil {
		return nil, err
	}
	gravadas, err := db.New(b).DefinirEtiquetas(ctx, db.DefinirEtiquetasParams{
		Etiquetas: etiquetas, TenantID: tenantID, ID: conversaID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNaoEncontrada
	}
	if err != nil {
		return nil, fmt.Errorf("definir etiquetas: %w", err)
	}
	return semNil(gravadas), nil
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
