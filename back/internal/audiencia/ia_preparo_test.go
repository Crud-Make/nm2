package audiencia

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Spec 055, parte B, sem banco: modo inválido não chama a IA; a blindagem e o contexto seguem o NM ONE.

func TestPrepararModoInvalidoNaoChamaIA(t *testing.T) {
	_, err := Preparar(t.Context(), nil, &processo.Assistente{}, pgtype.UUID{}, pgtype.UUID{}, "parecer", time.Now())
	if !errors.Is(err, errModoInvalido) {
		t.Fatalf("erro %v", err)
	}
}

func TestNormalizarPreparo(t *testing.T) {
	blocos := []Bloco{{Titulo: "vazio"}, {Titulo: "a", Itens: []string{"1"}}, {Titulo: "b", Itens: []string{"1"}},
		{Titulo: "c", Itens: []string{"1"}}, {Titulo: "d", Itens: []string{"1"}}, {Titulo: "e", Itens: []string{"1"}}}
	p := normalizarPreparo(Preparo{Modo: "outro", Blocos: blocos}, ModoPerguntas, time.Now())
	if len(p.Blocos) != maxBlocosPreparo || p.Blocos[0].Titulo != "a" || p.Modo != ModoPerguntas || p.Paragrafos == nil {
		t.Errorf("preparo %+v", p)
	}
}

func TestContextoDoPreparoSemProcessoESemDadoPessoalDaTestemunha(t *testing.T) {
	hoje := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	d := Detalhe{Audiencia: Audiencia{Tipo: "instrucao_julgamento", DataHora: hoje.Add(72 * time.Hour), Status: "agendada", Link: "https://x"}}
	ts := []Testemunha{{Nome: "Maria", Cpf: "12345678900", Telefone: "71999990000", Status: "confirmada"}}
	c := contextoDoPreparo(d, nil, ts, hoje)
	for _, quer := range []string{"não está vinculada a um processo", "faltam 3 dia(s)", "(audiência por vídeo)", "- Maria |", "Nenhum item de preparação"} {
		if !strings.Contains(c, quer) {
			t.Errorf("contexto sem %q:\n%s", quer, c)
		}
	}
	if strings.Contains(c, "12345678900") || strings.Contains(c, "71999990000") {
		t.Error("CPF ou telefone da testemunha foi para a IA")
	}
}
