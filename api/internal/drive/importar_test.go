package drive

import (
	"strings"
	"testing"
	"time"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
)

func TestPrecisaSoNovoOuAlterado(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	a := gdrive.Arquivo{ID: "x", ModificadoEm: t0}
	if !precisa(false, time.Time{}, a) {
		t.Error("arquivo nunca visto tem de ser importado")
	}
	if precisa(true, t0, a) {
		t.Error("mesma versão não pode duplicar")
	}
	if !precisa(true, t0.Add(-time.Minute), a) {
		t.Error("arquivo alterado tem de ser reimportado")
	}
}

func TestNomeDaFonte(t *testing.T) {
	if got := nomeDaFonte([]string{"Clientes", "Ana"}, "contrato.pdf"); got != "Drive · Clientes/Ana/contrato.pdf" {
		t.Errorf("nome = %q", got)
	}
	longo := nomeDaFonte([]string{strings.Repeat("p", 200)}, "fim.pdf")
	if n := len([]rune(longo)); n != nomeMaximo || !strings.HasSuffix(longo, "/fim.pdf") || !strings.HasPrefix(longo, "Drive · …") {
		t.Errorf("nome longo = %q (%d)", longo, n)
	}
}
