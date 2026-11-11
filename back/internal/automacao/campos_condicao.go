package automacao

import (
	"slices"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// CampoDeCondicao é o que o motor sabe de um campo de condição: o rótulo da tela, o alvo, os operadores aceitos e o
// seletor do valor (CondicaoCatalogoAutomacao.valor). É a fonte do catálogo (spec 055-E3) e da validação.
type CampoDeCondicao struct {
	Campo      string
	Rotulo     string
	Alvo       gatilho.Alvo
	Operadores []string
	Valor      string
}

// camposDeCondicao é o registro fechado de campo para operador (spec 055-E1); a ordem é a do contrato.
var camposDeCondicao = []CampoDeCondicao{
	{"canal", "Canal", gatilho.AlvoConversa, operadores, "texto"},
	{"origem", "Origem", gatilho.AlvoConversa, operadores, "texto"},
	{"etiquetas", "Etiquetas", gatilho.AlvoConversa, operadores, "texto"},
	{"texto_mensagem", "Texto da mensagem", gatilho.AlvoConversa, operadores, "texto"},
	{"status", "Status", gatilho.AlvoTarefa, []string{"e", "nao_e"}, "status"},
	{"grupo", "Grupo do status", gatilho.AlvoTarefa, []string{"e", "nao_e"}, "grupo"},
	{"prioridade", "Prioridade", gatilho.AlvoTarefa, []string{"e", "nao_e"}, "prioridade"},
	{"responsavel", "Responsável", gatilho.AlvoTarefa, []string{"e", "nao_e", opVazio}, "pessoa"},
	{"tag", "Tag", gatilho.AlvoTarefa, []string{"e", "nao_e"}, "tag"},
	{"nome", "Nome", gatilho.AlvoTarefa, []string{"contem"}, "texto"},
	{"tipo", "Tipo", gatilho.AlvoTarefa, []string{"e", "nao_e"}, "tipo"},
	{"criada_via", "Criada por", gatilho.AlvoTarefa, []string{"e"}, "fonte"},
	{"prazo", "Prazo", gatilho.AlvoTarefa, []string{opVazio, opVencido, opProximosDias}, "numero"},
}

// operadoresDe são os operadores do campo; campo fora do registro aceita os três da conversa.
func operadoresDe(campo string) []string {
	i := slices.IndexFunc(camposDeCondicao, func(c CampoDeCondicao) bool { return c.Campo == campo })
	if i < 0 {
		return operadores
	}
	return camposDeCondicao[i].Operadores
}
