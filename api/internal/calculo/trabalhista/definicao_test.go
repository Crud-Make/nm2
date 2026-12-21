package trabalhista

import (
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Cenário 1: grupos na ordem, chaves do cabeçalho exatas e observações por último.
func TestCatalogo(t *testing.T) {
	tipo := Novo().Tipo()
	if tipo.Tipo != tipoCalculo || tipo.Situacao != "em_conferencia" || tipo.Area != "trabalhista" {
		t.Fatalf("tipo: %+v", tipo)
	}
	var grupos []string
	for _, g := range tipo.Grupos {
		grupos = append(grupos, g.Chave)
	}
	if !slices.Equal(grupos, []string{"processo", "contrato", "pedidos", "liquidacao", "observacoes"}) {
		t.Errorf("grupos: %v", grupos)
	}
	processo := map[string]string{}
	for _, c := range tipo.Grupos[0].Campos {
		processo[c.Chave] = c.Rotulo
	}
	quer := map[string]string{"numeroProcesso": "Número do processo", "vara": "Vara do Trabalho", "autor": "Reclamante",
		"reu": "Reclamada", "documentoReu": "CNPJ/CPF da reclamada"}
	for k, v := range quer {
		if processo[k] != v {
			t.Errorf("processo.%s = %q, quer %q", k, processo[k], v)
		}
	}
	ultimo := tipo.Grupos[len(tipo.Grupos)-1].Campos
	if len(ultimo) != 1 || ultimo[0].Chave != "observacoes" || ultimo[0].Maximo != "4000" {
		t.Errorf("observacoes: %+v", ultimo)
	}
}

// Toda chave é única, toda condição aponta para um campo que existe e o valor dela é uma opção do campo.
func TestCondicoesEChaves(t *testing.T) {
	campos := map[string]motor.Campo{}
	for _, g := range Novo().Tipo().Grupos {
		for _, c := range g.Campos {
			if _, repetida := campos[c.Chave]; repetida {
				t.Errorf("chave repetida: %s", c.Chave)
			}
			campos[c.Chave] = c
		}
	}
	for _, c := range campos {
		if c.Condicao == nil {
			continue
		}
		alvo, ok := campos[c.Condicao.Campo]
		if !ok {
			t.Errorf("%s depende de %s, que não existe", c.Chave, c.Condicao.Campo)
			continue
		}
		for _, v := range c.Condicao.Valores {
			if alvo.Tipo == campoBooleano && v != "true" && v != "false" {
				t.Errorf("%s: condição %q num booleano", c.Chave, v)
			}
			if alvo.Tipo == campoOpcao && !slices.Contains(valores(alvo.Opcoes), v) {
				t.Errorf("%s: condição %q fora das opções de %s", c.Chave, v, alvo.Chave)
			}
		}
	}
	for _, d := range decisoes {
		if c, ok := campos[d.chave]; !ok || c.Padrao != d.opcoes[0].Valor {
			t.Errorf("decisão %s fora do formulário ou sem padrão", d.chave)
		}
	}
}
