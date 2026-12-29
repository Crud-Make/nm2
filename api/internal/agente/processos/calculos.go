package processos

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Calculos é o serviço de cálculos da spec 094 ((*calculo.Servico)), declarado aqui por quem usa.
type Calculos interface {
	Tipos(ctx context.Context) ([]motor.TipoDeCalculo, error)
	Calcular(ctx context.Context, quem sessao.Identidade, p motor.Pedido) (motor.Calculo, error)
	Obter(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (motor.Calculo, error)
	Listar(ctx context.Context, quem sessao.Identidade, f motor.Filtro) ([]motor.Calculo, error)
	Anexar(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, formato string, chave pgtype.UUID) (motor.Anexo, error)
}

// Ferramentas dos cálculos (spec 094, "Agente integrado"): nome, descrição e autonomia são o x-agente das rotas
// /v1/calculos do contrato; anexar é com-aprovacao e por isso só propõe a ação (cartão).
var (
	ListarTiposDeCalculo = ia.Ferramenta{Nivel: 1, Nome: "listar_tipos_de_calculo",
		Descricao: "Lista os tipos de cálculo (previdenciário, alimentos, cível, trabalhista, criminal) com os campos do formulário de cada um",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`)}
	FazerCalculo = ia.Ferramenta{Nivel: 2, Nome: "fazer_calculo",
		Descricao: "Faz o cálculo do tipo pedido com o formulário preenchido e grava; os números vêm só do motor",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["tipo","formulario"],"properties":{
		"tipo":{"type":"string","enum":["previdenciario_atrasados","alimentos_atrasados","civel_atualizacao","criminal_execucao","criminal_prescricao","trabalhista_rescisao_e_verbas"]},
		"formulario":{"type":"object","additionalProperties":true,"description":"valores pela chave de cada campo do catálogo; moeda e decimal como texto com ponto (\"1234.56\"), data AAAA-MM-DD, mês AAAA-MM, lista como array de objetos"},
		"observacoes":{"type":"string","maxLength":4000,"description":"as observações da pessoa, como ela escreveu"},
		"ajustesDoCaco":{"type":"array","maxItems":50,"description":"cada campo que você mudou por causa das observações","items":{"type":"object","additionalProperties":false,"required":["campo","para","trecho"],"properties":{
			"campo":{"type":"string","minLength":1,"maxLength":100},"de":{},"para":{},"trecho":{"type":"string","minLength":1,"maxLength":500}}}},
		"processo":{"type":"string","minLength":2,"maxLength":100,"description":"número do processo, nome do cliente ou parte contrária"},
		"cliente":{"type":"string","minLength":2,"maxLength":100,"description":"nome ou CPF/CNPJ do cliente"},
		"refazId":{"type":"string","format":"uuid","description":"o cálculo que este refaz"}}}`)}
	VerCalculo = ia.Ferramenta{Nivel: 1, Nome: "ver_calculo",
		Descricao: "Mostra um cálculo já feito, com os critérios e o resultado",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["calculoId"],"properties":{
		"calculoId":{"type":"string","format":"uuid"}}}`)}
	ListarCalculos = ia.Ferramenta{Nivel: 1, Nome: "listar_calculos",
		Descricao: "Lista os cálculos já feitos, de um processo ou de um cliente",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"processo":{"type":"string","minLength":2,"maxLength":100,"description":"número do processo, nome do cliente ou parte contrária"},
		"cliente":{"type":"string","minLength":2,"maxLength":100,"description":"nome ou CPF/CNPJ do cliente"},
		"limite":{"type":"integer","minimum":1,"maximum":100}}}`)}
	AnexarCalculoAoProcesso = ia.Ferramenta{Nivel: 2, Nome: "anexar_calculo_ao_processo",
		Descricao: "Anexa o arquivo do cálculo (PDF, Word ou Excel) à pasta do cliente, no processo do cálculo, depois que a pessoa confirma",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["calculoId","formato"],"properties":{
		"calculoId":{"type":"string","format":"uuid"},"formato":{"type":"string","enum":["pdf","docx","xlsx"]}}}`)}
)

// FerramentasDeCalculo são as cinco do x-agente de /v1/calculos.
var FerramentasDeCalculo = []ia.Ferramenta{ListarTiposDeCalculo, FazerCalculo, VerCalculo, ListarCalculos, AnexarCalculoAoProcesso}

// tiposDoCatalogo é o enum de tipo do POST /v1/calculos no contrato (etapa 1; os demais entram nas etapas 2 a 4).
var tiposDoCatalogo = map[string]bool{"previdenciario_atrasados": true, "alimentos_atrasados": true, "civel_atualizacao": true, "criminal_execucao": true, "criminal_prescricao": true, "trabalhista_rescisao_e_verbas": true}

const promptCalculos = `
Cálculos judiciais (atrasados do INSS e, quando estiverem no catálogo, alimentos, cível, trabalhista e criminal):
1. Pedido de cálculo: chame listar_tipos_de_calculo. Se citar cliente ou processo, veja o processo (ver_processo) e
   preencha o que o cadastro tem, marcando "(do cadastro)". Mostre só os campos obrigatórios que faltam e pare.
2. Com o formulário completo, leia as observações e mapeie cada uma para um campo ou critério do catálogo (ex.: "o
   título fixou INPC + 1% ao mês" vira o critério do título). Se alguma muda campo, responda "Entendi assim:" com cada
   mudança (campo, de, para) e o trecho que a motivou e pergunte se pode calcular; não chame fazer_calculo ainda.
   Observação que não cabe em campo nada muda: vai em observacoes, como texto.
3. Observação que pede o que a regra vigente não permite (ex.: "conta 2% de juros ao mês" sem título que diga isso):
   diga qual é a regra vigente, com a fonte do catálogo, e pergunte se o título fixou esse critério. Não aplique sem
   resposta.
4. Confirmado (ou sem mudança), chame fazer_calculo com o formulário, as observacoes e os ajustesDoCaco (campo, de,
   para, trecho), mais o processo ou o cliente. Responda em até 5 linhas copiando respostaPronta: os números do
   resumo, os critérios fora do padrão, os avisos e os links PDF, Word e Excel. Se podeAnexar, ofereça anexar ao
   processo e, aceito, chame anexar_calculo_ao_processo (a pessoa confirma no cartão).
Proibido: escrever valor, data ou percentual que fazer_calculo ou ver_calculo não devolveu; arredondar ou ajustar
número; calcular de cabeça quando o motor recusa (diga a série e o mês que faltam e ofereça refazer com a data da conta
no último mês disponível); escolher critério fora do padrão sem dizer; anexar sem a pessoa confirmar; mandar dado do
cliente para busca na web.
`

// calculos guarda o serviço; nil responde "cálculos indisponíveis" (até a integração com calculo.Servico).
type calculos struct{ servico Calculos }

// ComCalculos liga as ferramentas de cálculo (spec 094) ao Processos da equipe.
func (e *Equipe) ComCalculos(s Calculos) *Equipe {
	e.calculos = &calculos{servico: s}
	return e
}

const calculosIndisponiveis = "Os cálculos estão indisponíveis agora; diga isso à pessoa e não calcule por conta própria."

// chamarCalculo despacha as ferramentas de cálculo; tratada=false quando o nome não é delas.
func (v *vez) chamarCalculo(ctx context.Context, ch ia.Chamada) (ia.Resultado, bool) {
	if v.e.calculos == nil || !ehDeCalculo(ch.Nome) {
		return ia.Resultado{}, false
	}
	t := v.p.Quem.TenantID
	if !v.p.Quem.Papel.Alcanca(papelDaEscrita) {
		return equipe.Recusar(ctx, ch.Nome, t, semPermissao), true
	}
	if v.e.calculos.servico == nil {
		return equipe.Recusar(ctx, ch.Nome, t, calculosIndisponiveis), true
	}
	switch ch.Nome {
	case ListarTiposDeCalculo.Nome:
		return v.listarTipos(ctx), true
	case FazerCalculo.Nome:
		return v.fazerCalculo(ctx, ch), true
	case VerCalculo.Nome:
		return v.verCalculo(ctx, ch), true
	case ListarCalculos.Nome:
		return v.listarCalculos(ctx, ch), true
	}
	return v.proporAnexar(ctx, ch), true
}

func ehDeCalculo(nome string) bool {
	for _, f := range FerramentasDeCalculo {
		if f.Nome == nome {
			return true
		}
	}
	return false
}
