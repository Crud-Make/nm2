package orquestrador

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
)

// Conteúdo ou destino mudou depois de proposto: o aceite não executa e fecha como 409 (spec 092).
func TestComecarNa_HashMudadoFalha(t *testing.T) {
	p := db.PropostasAgenteInterno{Tipo: "controladoria.nivel.criar_pasta", Resumo: "Cria a pasta: {}", Rascunho: []byte(`{"chamadas":[]}`)}
	p.HashConteudo = pgtype.Text{String: hashConteudo(p.Tipo, p.Resumo, []byte(`{"outro":1}`)), Valid: true}
	_, err := comecarNa(t.Context(), nil, p)
	if !errors.Is(err, ErrPropostaMudou) || !errors.Is(err, ErrPropostaFechada) {
		t.Fatalf("err = %v", err)
	}
}
