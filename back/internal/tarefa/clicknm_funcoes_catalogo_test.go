package tarefa

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"
)

// goldenDasFuncoes é o catálogo de funções ligáveis que a tela mostra (spec 055-A2, item 2).
const goldenDasFuncoes = "testdata/funcoes_catalogo.json"

// TestCatalogoFuncoesIgualAoGolden: o catálogo não muda sem querer. Mudou de propósito, rode com ATUALIZA_GOLDEN=1,
// confira o diff e o CHECK da migration.
func TestCatalogoFuncoesIgualAoGolden(t *testing.T) {
	quero, err := json.MarshalIndent(CatalogoFuncoes, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	quero = append(quero, '\n')
	if os.Getenv("ATUALIZA_GOLDEN") == "1" {
		if err := os.WriteFile(goldenDasFuncoes, quero, 0o644); err != nil { //nolint:gosec // arquivo do repo
			t.Fatal(err)
		}
		return
	}
	tem, err := os.ReadFile(goldenDasFuncoes)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(tem, quero) {
		t.Errorf("%s divergiu do catálogo do Go: rode com ATUALIZA_GOLDEN=1", goldenDasFuncoes)
	}
}

func TestResolverFuncoesHerdaListaPastaEspacoCatalogo(t *testing.T) {
	fs := estadoDe(resolverFuncoes(map[string]bool{"tags": false}, map[string]bool{"tags": true, "tempo": false},
		map[string]bool{"tempo": true, "prioridade": false}))
	if fs["tags"] || fs["tempo"] || fs["prioridade"] || !fs["estimativa"] || fs[funcaoReagendarDependentes] {
		t.Fatalf("herança errada: %+v", fs)
	}
	for _, f := range resolverFuncoes(map[string]bool{"tags": false}, map[string]bool{"tempo": false}) {
		if (f.Chave == "tags") == f.Herdada {
			t.Fatalf("herdada só quando não há linha própria: %+v", f)
		}
	}
}

func TestCascatearDependenciaNosDoisSentidos(t *testing.T) {
	atual := estadoDe(resolverFuncoes())
	atual["estimativa"], atual["sprints"] = false, false
	final, ligou, desligou := cascatear(atual, map[string]bool{"sprints": true})
	if !final["sprints"] || !final["estimativa"] || !slices.Equal(ligou, []string{"estimativa"}) || len(desligou) != 0 {
		t.Fatalf("ligar sprints liga estimativa: %v %v %v", final, ligou, desligou)
	}
	final, ligou, desligou = cascatear(estadoDe(resolverFuncoes()), map[string]bool{"estimativa": false})
	if final["sprints"] || final["estimativa"] || len(ligou) != 0 || !slices.Equal(desligou, []string{"sprints"}) {
		t.Fatalf("desligar estimativa desliga sprints: %v %v %v", final, ligou, desligou)
	}
	final, _, desligou = cascatear(atual, map[string]bool{"sprints": true, "estimativa": false})
	if final["sprints"] || final["estimativa"] || !slices.Equal(desligou, []string{"sprints"}) {
		t.Fatalf("pedido contraditório fica consistente (desligado): %v %v", final, desligou)
	}
	final, ligou, desligou = cascatear(estadoDe(resolverFuncoes()), map[string]bool{"tags": true})
	if !final["tags"] || len(ligou)+len(desligou) != 0 {
		t.Fatalf("o mesmo valor não cascateia: %v %v", ligou, desligou)
	}
}

func TestDiasUteisPulamFimDeSemanaEFeriado(t *testing.T) {
	sp := func(a, m, d int) time.Time { return time.Date(a, time.Month(m), d, 18, 0, 0, 0, FusoSP) }
	// sexta 13/11/2026 → segunda 16/11 é 1 dia útil; até sexta 20/11 (Consciência Negra, feriado nacional) são 4
	if n := diasUteisEntre(sp(2026, 11, 13), sp(2026, 11, 16)); n != 1 {
		t.Fatalf("sexta → segunda = %d", n)
	}
	if n := diasUteisEntre(sp(2026, 11, 16), sp(2026, 11, 13)); n != -1 {
		t.Fatalf("de volta = %d", n)
	}
	if n := diasUteisEntre(sp(2026, 11, 16), sp(2026, 11, 23)); n != 4 {
		t.Fatalf("com o feriado de 20/11 = %d", n)
	}
	if got := andarDiasUteis(sp(2026, 11, 19), 1); !got.Equal(sp(2026, 11, 23)) {
		t.Fatalf("quinta + 1 útil pula feriado e fim de semana: %v", got)
	}
	if got := andarDiasUteis(sp(2026, 11, 23), -1); !got.Equal(sp(2026, 11, 19)) {
		t.Fatalf("segunda − 1 útil volta para quinta: %v", got)
	}
}
