package prescricaopenal

import (
	"context"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func TestRecusasComCampo(t *testing.T) {
	muitas := make([]map[string]any, maxSuspensoes+1)
	for i := range muitas {
		muitas[i] = map[string]any{"motivo": "art366", "de": "2022-01-01", "ate": "2022-01-02"}
	}
	casos := []struct {
		nome  string
		extra map[string]any
		campo string
	}{
		{"sem pena máxima", map[string]any{"penaMaximaAnos": nil}, "penaMaximaAnos"},
		{"pena negativa", map[string]any{"penaMaximaMeses": -1}, "penaMaximaMeses"},
		{"sem data do fato", map[string]any{"dataFato": ""}, "dataFato"},
		{"data impossível", map[string]any{"dataSentenca": "2025-02-30"}, "dataSentenca"},
		{"fato depois da referência", map[string]any{"dataFato": "2027-01-01"}, "dataFato"},
		{"marco antes do fato", map[string]any{"dataRecebimentoDenuncia": "2020-01-01"}, "dataRecebimentoDenuncia"},
		{"sentença antes da denúncia", map[string]any{"dataSentenca": "2022-01-01"}, "dataSentenca"},
		{"sentença sem pena aplicada", map[string]any{"penaAplicadaAnos": nil, "penaAplicadaMeses": nil}, "penaAplicadaAnos"},
		{"pronúncia sem denúncia", map[string]any{"dataRecebimentoDenuncia": nil, "dataSentenca": nil,
			"dataTransitoAcusacao": nil, "dataPronuncia": "2022-05-01"}, "dataPronuncia"},
		{"fuga sem restante", map[string]any{"dataTransitoAmbas": "2025-06-01", "dataInicioCumprimento": "2025-07-01",
			"dataInterrupcaoExecucao": "2025-08-01"}, "penaRestanteAnos"},
		{"nascimento depois do fato", map[string]any{"dataNascimentoReu": "2021-03-01"}, "dataNascimentoReu"},
		{"tipo do fato inválido", map[string]any{"tipoFato": "culposo"}, "tipoFato"},
		{"vítima sem nascimento", map[string]any{"tipoFato": "crianca_adolescente"}, "dataNascimentoVitima"},
		{"21 suspensões (cenário 42)", map[string]any{"suspensoes": muitas}, "suspensoes"},
		{"suspensão invertida", map[string]any{"suspensoes": []map[string]any{{"de": "2023-01-02", "ate": "2023-01-01"}}},
			"suspensoes[0].de"},
		{"preso por outro motivo antes do trânsito", map[string]any{"suspensoes": []map[string]any{
			{"motivo": "preso_outro_motivo", "de": "2023-01-01"}}}, "suspensoes[0].de"},
		{"tipo errado", map[string]any{"reincidente": "sim"}, "reincidente"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: form(furto, c.extra), Hoje: hojeDeTeste}, nil)
			var ec *motor.ErroDeCampo
			if !errors.As(err, &ec) || ec.Campo != c.campo {
				t.Errorf("erro = %v, quer campo %s", err, c.campo)
			}
		})
	}
}

func TestCatalogo(t *testing.T) {
	tipo := Novo().Tipo()
	if tipo.Tipo != "criminal_prescricao" || tipo.Area != "criminal" {
		t.Fatalf("tipo = %s / %s", tipo.Tipo, tipo.Area)
	}
	chaves := map[string]bool{}
	for _, g := range tipo.Grupos {
		for _, c := range g.Campos {
			chaves[c.Chave] = true
		}
	}
	for _, k := range []string{"numeroProcesso", "vara", "autor", "reu", "crime", "penaMaximaAnos", "penaAplicadaAnos",
		"tipoFato", "dataFato", "dataNascimentoReu", "reincidente", "violenciaSexualMulher", "dataRecebimentoDenuncia",
		"dataPronuncia", "dataConfirmacaoPronuncia", "dataSentenca", "dataAcordao", "dataTransitoAcusacao",
		"dataTransitoAmbas", "dataInicioCumprimento", "dataReincidencia", "suspensoes", "dataReferencia"} {
		if !chaves[k] {
			t.Errorf("formulário sem o campo %s", k)
		}
	}
	proc := tipo.Grupos[0].Campos
	if proc[2].Chave != "autor" || proc[2].Rotulo != "Autor" || proc[2].Padrao != "Ministério Público" ||
		proc[3].Chave != "reu" || proc[3].Rotulo != "Réu" {
		t.Errorf("partes: %+v / %+v", proc[2], proc[3])
	}
	ultimo := tipo.Grupos[len(tipo.Grupos)-1]
	if ultimo.Chave != "observacoes" || ultimo.Campos[len(ultimo.Campos)-1].Chave != "observacoes" {
		t.Errorf("observações não é o último: %s", ultimo.Chave)
	}
}

func TestQuadroDeCriterios(t *testing.T) {
	r := calcular(t, form(furto))
	if c := criterio(t, r, "contagem"); c.Escolha != convencaoContagem || c.Fonte != "CP art. 10" {
		t.Errorf("contagem: %+v", c)
	}
	if c := criterio(t, r, "reducaoIdade"); c.Escolha != "prazos pela metade: réu menor de 21 anos ao tempo do crime" {
		t.Errorf("redução: %s", c.Escolha)
	}
	criterio(t, r, "retroativa")
	criterio(t, r, "reincidencia")
	if len(r.Tabelas) != 3 || r.Tabelas[0].Titulo != "Prazos" || r.Tabelas[1].Titulo != "Intervalos" {
		t.Errorf("tabelas: %d", len(r.Tabelas))
	}
}
