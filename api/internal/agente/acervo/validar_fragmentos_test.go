package acervo

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// modeloValidador pede validar_fragmentos de um arquivo e responde com o que voltou.
type modeloValidador struct{}

func (modeloValidador) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	if len(p.Mensagens) > 1 {
		return ia.Resposta{Texto: "Validação: " + p.Mensagens[len(p.Mensagens)-1].Texto}, nil
	}
	return ia.Resposta{Chamadas: []ia.Chamada{{ID: "1", Nome: ValidarFragmentos.Nome, Entrada: []byte(`{"arquivo":" espacos/12/006.md "}`)}}}, nil
}

// Spec 091, "Correção e validação": validar_fragmentos roda pelo tenant de quem pergunta, com o arquivo pedido.
func TestValidarFragmentos_PeloTenantDeQuemPergunta(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return nil, nil }
	tenant := pgtype.UUID{Bytes: [16]byte{9}, Valid: true}
	var validado pgtype.UUID
	var arquivo string
	validar := func(_ context.Context, t pgtype.UUID, a string) (any, error) {
		validado, arquivo = t, a
		return map[string]int{"fontesConferidas": 1}, nil
	}
	p := equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "valide os fragmentos do 006.md"}}}
	p.Quem.TenantID = tenant
	r, err := New(buscar, modeloValidador{}).ComValidacao(validar).ResponderEquipe(context.Background(), p)
	if err != nil || validado != tenant || arquivo != "espacos/12/006.md" || !strings.HasPrefix(r.Texto, "Validação") {
		t.Fatalf("tenant=%v arquivo=%q texto=%q err=%v", validado, arquivo, r.Texto, err)
	}
}
