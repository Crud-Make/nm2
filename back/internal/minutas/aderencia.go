package minutas

import (
	"errors"
	"slices"
)

// Aderência ao modelo (spec 056, item 13), como no contrato; vazio no corpo vira rigoroso.
const (
	AderenciaFlexivel = "flexivel"
	AderenciaRigoroso = "rigoroso"
	AderenciaMolde    = "molde"
)

// ErrMoldeSemDocx é o Molde pedido com modelo que não é .docx (o PDF não tem formatação para manter): vira 422.
var ErrMoldeSemDocx = errors.New("minutas: o Molde precisa do modelo em .docx")

func aderenciaComPadrao(a string) string {
	if a == "" {
		return AderenciaRigoroso
	}
	return a
}

// aderenciaValida: só o modo minuta muda a aderência; o Molde exige modelo e a Instantânea (o .docx é conferido depois).
func aderenciaValida(p Pedido, modo string, o opcoes) bool {
	a := aderenciaComPadrao(p.Aderencia)
	if !slices.Contains([]string{AderenciaFlexivel, AderenciaRigoroso, AderenciaMolde}, a) {
		return false
	}
	if modo != ModoMinuta && a != AderenciaRigoroso {
		return false
	}
	return a != AderenciaMolde || (p.ModeloID.Valid && o.planejamento != PlanejamentoPlanejada)
}
