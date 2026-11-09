package automacao

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// goldenDoCatalogo é o catálogo que o mock e os testes do front usam (mocks/catalogo.ts importa este JSON).
const goldenDoCatalogo = "../../../web/src/features/automacoes/mocks/catalogo.json"

// TestCatalogoIgualAoGoldenDoFront: o mock do front não diverge do Go. Mudou o registro, rode com
// ATUALIZA_GOLDEN=1 para regravar o arquivo e confira o diff.
func TestCatalogoIgualAoGoldenDoFront(t *testing.T) {
	quero, err := json.MarshalIndent(MontarCatalogo(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	quero = append(quero, '\n')
	if os.Getenv("ATUALIZA_GOLDEN") == "1" {
		if err := os.WriteFile(goldenDoCatalogo, quero, 0o644); err != nil { //nolint:gosec // arquivo do repo, lido pelo front
			t.Fatal(err)
		}
		return
	}
	tem, err := os.ReadFile(goldenDoCatalogo)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(tem, quero) {
		t.Errorf("%s divergiu do catálogo do Go: rode com ATUALIZA_GOLDEN=1 e ajuste os testes do front", goldenDoCatalogo)
	}
}
