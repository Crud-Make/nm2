package historico

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func reconTexto(s string) *string { return &s }

func TestCategorizarAsQuatroCategoriasEACausa(t *testing.T) {
	regs := []registroReconciliar{
		{IDExterno: "a1", Titulo: reconTexto("Contrato"), Status: reconTexto("ABERTA"), Lista: reconTexto("L")},
		{IDExterno: "a2", Titulo: reconTexto("Outro")},
		{IDExterno: "a3", Titulo: reconTexto("Velho")},
		{IDExterno: "a4"},
		{IDExterno: "a5", Titulo: reconTexto("Antigo"), Status: reconTexto(semValorNaOrigem)},
		{IDExterno: "a6"},
		{IDExterno: "a7"},
		{IDExterno: "a8"},
	}
	imp := map[string]SituacaoImportacao{
		"a1": {NoMapa: true, TarefaExiste: true, Titulo: "Contrato", Status: "aberta", Lista: "L"},
		"a2": {NoMapa: true, TarefaExiste: false},
		"a3": {NoMapa: true, TarefaExiste: true, Arquivada: true},
		"a4": {FalhaRegistrada: "lista sem par"},
		"a5": {NoMapa: true, TarefaExiste: true, Titulo: "Novo", Status: "qualquer"},
		"a7": {NoMapa: true, TarefaExiste: true},
		"a8": {NoMapa: true, TarefaExiste: true},
		"z9": {NoMapa: true, TarefaExiste: true},
	}
	ac := map[string]SituacaoAcervo{"a1": {Ativo: true}, "a5": {Ativo: true}, "a7": {SoArquivada: true}, "z8": {Ativo: true}}
	got := map[string]ItemReconciliacao{}
	for _, it := range categorizar(regs, imp, ac) {
		got[it.IDExterno] = it
	}
	casos := []struct{ id, cat, causa string }{
		{"a1", EmTodos, ""}, {"a2", SoHistorico, "tarefa apagada no NM"}, {"a3", SoHistorico, "tarefa arquivada no NM"},
		{"a4", SoHistorico, "falha da importação: lista sem par"}, {"a5", MetadadoDivergente, semCausa},
		{"a6", SoHistorico, semCausa}, {"a7", SoHistorico, "só em fonte arquivada do acervo"}, {"a8", SoHistorico, semCausa},
		{"z8", ForaDoHistorico, semCausa}, {"z9", ForaDoHistorico, semCausa},
	}
	if len(got) != len(casos) {
		t.Fatalf("itens = %d, quero %d", len(got), len(casos))
	}
	for _, c := range casos {
		if g := got[c.id]; g.Categoria != c.cat || g.Causa != c.causa {
			t.Errorf("%s = %s/%q, quero %s/%q", c.id, g.Categoria, g.Causa, c.cat, c.causa)
		}
	}
	if d := got["a5"].Divergencias; len(d) != 1 || d[0].Campo != "titulo" || *d[0].Historico != "Antigo" || d[0].Atual != "Novo" {
		t.Errorf("divergências de a5 = %+v; status 'não retornado' não diverge", d)
	}
}

func TestPaginarReconciliacaoSemRepetirEAssinaturaEstavel(t *testing.T) {
	var foto pgtype.UUID
	foto.Valid, foto.Bytes[0] = true, 1
	itens := []ItemReconciliacao{{IDExterno: "1", Categoria: EmTodos}, {IDExterno: "2", Categoria: SoHistorico},
		{IDExterno: "3", Categoria: EmTodos}, {IDExterno: "4", Categoria: EmTodos}}
	p1, err := paginarReconciliacao(itens, foto, EmTodos, "", 2)
	if err != nil || len(p1.Itens) != 2 || p1.ProximoCursor == "" || p1.Resumo[EmTodos] != 3 || p1.Resumo[SoHistorico] != 1 {
		t.Fatalf("página 1 = %+v, %v", p1, err)
	}
	p2, err := paginarReconciliacao(itens, foto, EmTodos, p1.ProximoCursor, 2)
	if err != nil || len(p2.Itens) != 1 || p2.Itens[0].IDExterno != "4" || p2.ProximoCursor != "" {
		t.Fatalf("página 2 = %+v, %v", p2, err)
	}
	if p1.Assinatura != p2.Assinatura {
		t.Error("assinatura muda entre páginas")
	}
	if _, err := paginarReconciliacao(itens, foto, SoHistorico, p1.ProximoCursor, 2); !errors.Is(err, ErrCursorInvalido) {
		t.Errorf("cursor de outra categoria = %v", err)
	}
	if _, err := paginarReconciliacao(itens, foto, EmTodos, "lixo!", 2); !errors.Is(err, ErrCursorInvalido) {
		t.Errorf("cursor adulterado = %v", err)
	}
	outra := itens[:3]
	if q, _ := paginarReconciliacao(outra, foto, EmTodos, "", 2); q.Assinatura == p1.Assinatura {
		t.Error("conjuntos diferentes com a mesma assinatura")
	}
}
