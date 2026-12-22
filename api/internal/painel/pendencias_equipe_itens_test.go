package painel

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func fmtSlice(s []string) string { return fmt.Sprint(s) }

func TestTituloDocumentos_AteCincoEMaisN(t *testing.T) {
	casos := map[string][]string{
		"Faltam RG":                     {"RG"},
		"Faltam A, B, C, D, E":          {"A", "B", "C", "D", "E"},
		"Faltam A, B, C, D, E e mais 2": {"A", "B", "C", "D", "E", "F", "G"},
	}
	for quero, rotulos := range casos {
		if got := tituloDocumentos(rotulos); got != quero {
			t.Errorf("%v = %q, quero %q", rotulos, got, quero)
		}
	}
}

func TestCompararItens_FatalPrazoTipoAntiguidade(t *testing.T) {
	agora := time.Now()
	cedo, tarde := agora.Add(time.Hour), agora.Add(72*time.Hour)
	itens := []ItemPendente{
		{Titulo: "doc velho", Tipo: itemDocumento, criado: agora.Add(-48 * time.Hour)},
		{Titulo: "pendência", Tipo: itemPendencia, criado: agora},
		{Titulo: "tarefa sem prazo", Tipo: itemTarefa, criado: agora},
		{Titulo: "tarefa tarde", Tipo: itemTarefa, Prazo: &tarde},
		{Titulo: "fatal", Tipo: itemTarefa, Prazo: &cedo, Fatal: true},
		{Titulo: "doc novo", Tipo: itemDocumento, criado: agora},
	}
	slices.SortFunc(itens, compararItens)
	var got []string
	for _, it := range itens {
		got = append(got, it.Titulo)
	}
	if fmtSlice(got) != "[fatal tarefa tarde tarefa sem prazo pendência doc velho doc novo]" {
		t.Fatalf("ordem = %v", got)
	}
}

func TestMontarPessoa_CortaEmCinquentaComTotalReal(t *testing.T) {
	itens := make([]ItemPendente, 60)
	for i := range itens {
		itens[i] = ItemPendente{Tipo: itemTarefa, Fatal: i%2 == 0}
	}
	p := montarPessoa(nil, "x", itens)
	if p.Total != 60 || p.Fatais != 30 || len(p.Itens) != maxItensPorPessoa || !p.Itens[0].Fatal {
		t.Fatalf("pessoa = total %d fatais %d itens %d", p.Total, p.Fatais, len(p.Itens))
	}
}
