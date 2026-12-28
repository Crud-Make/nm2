package tarefa

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Spec 102, cenário 10: o valor de cada tipo de campo em texto para ler.
func TestValorParaLer(t *testing.T) {
	opcoes := ConfigCampo{Opcoes: []OpcaoCampo{{ID: "o1", Nome: "Cível"}, {ID: "o2", Nome: "Trabalhista"}}}
	nomes := map[string]string{"p1": "Dra. Ana"}
	for _, c := range []struct {
		tipo         string
		cfg          ConfigCampo
		valor, quero string
	}{
		{tipoCampoTexto, ConfigCampo{}, `"abc"`, "abc"}, {tipoCampoTexto, ConfigCampo{}, `null`, ""},
		{tipoCampoMoeda, ConfigCampo{Moeda: "BRL"}, `1500050`, "BRL 15000,50"},
		{tipoCampoListaSuspensa, opcoes, `"o1"`, "Cível"}, {tipoCampoEtiquetas, opcoes, `["o2","o1"]`, "Cível, Trabalhista"},
		{tipoCampoPessoas, ConfigCampo{}, `["p1","p9"]`, "Dra. Ana, " + foraDoNM}, {tipoCampoCaixa, ConfigCampo{}, `true`, "Sim"},
		{tipoCampoProgresso, ConfigCampo{}, `40`, "40%"}, {tipoCampoAvaliacao, ConfigCampo{}, `4`, "4"},
		{tipoCampoData, ConfigCampo{}, `{"data":"2025-03-10T15:00:00Z","comHora":true}`, "10/03/2025 12:00"},
		{tipoCampoLocal, ConfigCampo{}, `{"endereco":"Rua A, 1"}`, "Rua A, 1"},
	} {
		if v := valorParaLer(CampoPersonalizado{Tipo: c.tipo, Config: c.cfg}, []byte(c.valor), nomes); v != c.quero {
			t.Errorf("%s %s = %q, quer %q", c.tipo, c.valor, v, c.quero)
		}
	}
	if s := textoDoConflito(strings.Repeat("ã", 900)); utf8.RuneCountInString(s) > maxTextoConflito {
		t.Errorf("texto com %d runas, o contrato aceita %d", utf8.RuneCountInString(s), maxTextoConflito)
	}
}
