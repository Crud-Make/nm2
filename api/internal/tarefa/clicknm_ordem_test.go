package tarefa

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// Propriedade (spec 055, item 19): inserir em qualquer ponto sempre cabe entre os vizinhos, sem renumerar.
func TestChaveEntre_InserirEmQualquerPontoMantemAOrdem(t *testing.T) {
	r := rand.New(rand.NewPCG(55, 1)) //nolint:gosec // sorteio de teste
	chaves := []string{}
	for range 2000 {
		i := r.IntN(len(chaves) + 1)
		antes, depois := "", ""
		if i > 0 {
			antes = chaves[i-1]
		}
		if i < len(chaves) {
			depois = chaves[i]
		}
		nova, err := ChaveEntre(antes, depois)
		if err != nil {
			t.Fatalf("entre %q e %q: %v", antes, depois, err)
		}
		if (antes != "" && nova <= antes) || (depois != "" && nova >= depois) {
			t.Fatalf("%q fora de %q..%q", nova, antes, depois)
		}
		chaves = slices.Insert(chaves, i, nova)
	}
	if !slices.IsSorted(chaves) {
		t.Fatal("as chaves saíram da ordem")
	}
}

func TestChaveEntre_ParForaDeOrdemEhErro(t *testing.T) {
	for _, par := range [][2]string{{"b", "a"}, {"a", "a"}, {"a0", ""}, {"a-", ""}} {
		if _, err := ChaveEntre(par[0], par[1]); err == nil {
			t.Fatalf("%q, %q deveria ser erro", par[0], par[1])
		}
	}
}

func TestChaveEntre_SempreNoFimCresceDevagar(t *testing.T) {
	ultima := ""
	for range 1000 {
		nova, err := ChaveEntre(ultima, "")
		if err != nil {
			t.Fatal(err)
		}
		ultima = nova
	}
	if len(ultima) > 40 {
		t.Fatalf("chave longa demais depois de 1000 no fim: %d", len(ultima))
	}
}

// Reproduz o CI do PR #351: a semente "a0" (zero no fim) gravada pelos testes era recusada ao pôr o 2º item no fim.
func TestChaveEntre_ZeroNoFimNaoSegueNoFim(t *testing.T) {
	if _, err := ChaveEntre("a0", ""); !errors.Is(err, ErrOrdem) {
		t.Fatalf("depois de \"a0\" = %v, quero ErrOrdem", err)
	}
	if c, err := ChaveEntre("a", ""); err != nil || c <= "a" {
		t.Fatalf("depois de \"a\" = %q %v", c, err)
	}
}
