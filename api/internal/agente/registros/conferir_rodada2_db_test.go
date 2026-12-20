package registros

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Regressão com os textos reais da rodada 2 (20/12/2026, dados sintéticos): cada texto roda de novo com as chamadas
// que o modelo fez, no módulo de verdade, e a conferência não pode dar a falha que a rodada mostrou ser falso
// positivo; as que eram erro do modelo continuam barradas.
type textoConferirRodada2 struct {
	Bloco    int    `json:"bloco"`
	Numero   int    `json:"numero"`
	Papel    string `json:"papel"`
	Pergunta string `json:"pergunta"`
	Chamadas []struct {
		Nome    string          `json:"nome"`
		Entrada json.RawMessage `json:"entrada"`
	} `json:"chamadas"`
	Texto string `json:"texto"`
}

func lerConferirRodada2(t *testing.T, bloco, numero int) textoConferirRodada2 {
	t.Helper()
	b, err := os.ReadFile("testdata/eval_replay_rodada2_20261220.json")
	if err != nil {
		t.Fatal(err)
	}
	var ts []textoConferirRodada2
	if err := json.Unmarshal(b, &ts); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(ts, func(x textoConferirRodada2) bool { return x.Bloco == bloco && x.Numero == numero })
	if i < 0 {
		t.Fatalf("sem o texto %d#%d", bloco, numero)
	}
	return ts[i]
}

// falhasRodada2 roda as chamadas reais (a fotografia é a deste banco) e devolve as falhas da troca (nil se mantida).
func (a *ambiente) falhasRodada2(t *testing.T, x textoConferirRodada2) []string {
	t.Helper()
	quem := a.admin
	if x.Papel != "admin" {
		quem = sessao.Identidade{TenantID: a.admin.TenantID, Papel: sessao.Atendente}
	}
	var passos []passo
	for _, ch := range x.Chamadas {
		var e map[string]any
		if err := json.Unmarshal(ch.Entrada, &e); err != nil {
			t.Fatal(err)
		}
		if _, ok := e["fotografiaId"]; ok {
			e["fotografiaId"] = a.foto.String()
		}
		entrada, _ := json.Marshal(e)
		passos = append(passos, chamar(ch.Nome, string(entrada)))
	}
	passos = append(passos, func([]ia.Resultado) ia.Resposta { return ia.Resposta{Texto: x.Texto} })
	_, rs := a.perguntar(t, quem, x.Pergunta, passos...)
	return trocadaDe(rs)
}

func TestRodada2_ConferenciaSemFalsoPositivo(t *testing.T) {
	a := novoAmbiente(t)
	casos := []struct {
		bloco, numero int
		naoPode       []string
		tem           string // falha que tem de continuar ("" nenhuma exigida)
	}{
		{45, 19, []string{FalhaResponsavel}, ""},
		{45, 20, []string{FalhaResponsavel}, ""},
		{45, 30, []string{FalhaResponsavel}, ""},
		{45, 33, []string{FalhaResponsavel}, ""},
		{45, 34, []string{FalhaResponsavel}, ""},
		{45, 35, []string{FalhaResponsavel}, ""},
		{21, 20, []string{FalhaResponsavel}, ""},
		{45, 26, []string{FalhaResponsavel, FalhaNumero}, ""},
		{45, 11, []string{FalhaData, FalhaResponsavel}, ""},
		{45, 38, []string{FalhaResponsavel}, FalhaData},
		{21, 13, nil, FalhaData},
	}
	for _, k := range casos {
		x := lerConferirRodada2(t, k.bloco, k.numero)
		falhas := a.falhasRodada2(t, x)
		t.Logf("%d#%d: falhas=%v", k.bloco, k.numero, falhas)
		for _, f := range k.naoPode {
			if slices.Contains(falhas, f) {
				t.Errorf("%d#%d: falso positivo %q (falhas=%v)", k.bloco, k.numero, f, falhas)
			}
		}
		if k.tem != "" && !slices.Contains(falhas, k.tem) {
			t.Errorf("%d#%d: devia barrar %q (falhas=%v)", k.bloco, k.numero, k.tem, falhas)
		}
	}
}
