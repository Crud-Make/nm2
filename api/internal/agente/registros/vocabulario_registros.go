package registros

import (
	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/historico"
)

// vocabularioRegistros é o que o domínio registros pluga no núcleo de fatos: o núcleo não conhece ClickUp nem
// tarefa (decisão 036, Extensibilidade). As chaves de dimensão são as dos filtros da evidência (evidencia_campos.go)
// e as do agrupamento (entrada.go); as de campo, as de Item.Campos.
func vocabularioRegistros() fatos.Vocabulario {
	return fatos.Vocabulario{
		Dominio:  dominioRegistros,
		Entidade: fatos.Nome{Singular: "tarefa", Plural: "tarefas"},
		Bases: map[string]string{
			historico.BaseHistorico: "na fotografia histórica do ClickUp",
			historico.BaseAtual:     "na base atual do NM (tarefas de hoje)",
		},
		NomesBase: map[string]string{historico.BaseHistorico: "base histórica", historico.BaseAtual: "base atual"},
		Origem:    origemRegistros,
		Prazos:    map[string]bool{"prazo": true},
		Pessoas:   map[string]bool{"responsaveis": true, "responsavel": true},
		Dimensoes: dimensoesRegistros,
		Campos:    camposRegistros,
		Feminino:  femininoRegistros,
	}
}

var (
	nomeEspaco      = fatos.Nome{Singular: "espaço", Plural: "espaços"}
	nomePasta       = fatos.Nome{Singular: "pasta", Plural: "pastas"}
	nomeLista       = fatos.Nome{Singular: "lista", Plural: "listas"}
	nomeStatus      = fatos.Nome{Singular: "status", Plural: "status"}
	nomePrioridade  = fatos.Nome{Singular: "prioridade", Plural: "prioridades"}
	nomeResponsavel = fatos.Nome{Singular: "responsável", Plural: "responsáveis"}
	nomeArquivada   = fatos.Nome{Singular: "arquivamento", Plural: "arquivamentos"}
	nomeValidacao   = fatos.Nome{Singular: "validação operacional", Plural: "validações operacionais"}
)

var dimensoesRegistros = map[string]fatos.Nome{
	"espacos": nomeEspaco, "espaco": nomeEspaco,
	"pastas": nomePasta, "pasta": nomePasta,
	"listas": nomeLista, "lista": nomeLista,
	"status":      nomeStatus,
	"prioridades": nomePrioridade, "prioridade": nomePrioridade,
	"responsaveis": nomeResponsavel, "responsavel": nomeResponsavel,
	"situacaoResponsaveis": {Singular: "situação do responsável", Plural: "situações do responsável"},
	"situacaoPrazo":        {Singular: "situação do prazo", Plural: "situações do prazo"},
	"situacao_prazo":       {Singular: "situação do prazo", Plural: "situações do prazo"},
	"mes_prazo":            {Singular: "mês do prazo", Plural: "meses do prazo"},
	"prazo.de":             {Singular: "prazo a partir de", Plural: "prazo a partir de"},
	"prazo.ate":            {Singular: "prazo até", Plural: "prazo até"},
	"inicio.de":            {Singular: "início a partir de", Plural: "início a partir de"},
	"inicio.ate":           {Singular: "início até", Plural: "início até"},
	"arquivada":            nomeArquivada,
	"validacaoOperacional": nomeValidacao, "validacao_operacional": nomeValidacao,
	"ids": {Singular: "ID", Plural: "IDs"},
}

var camposRegistros = map[string]fatos.Nome{
	"prazo":                {Singular: "prazo", Plural: "prazos"},
	"inicio":               {Singular: "início", Plural: "inícios"},
	"responsaveis":         nomeResponsavel,
	"status":               nomeStatus,
	"prioridade":           nomePrioridade,
	"lista":                nomeLista,
	"espaco":               nomeEspaco,
	"pasta":                nomePasta,
	"arquivada":            nomeArquivada,
	"validacaoOperacional": nomeValidacao,
	"categoria":            {Singular: "categoria", Plural: "categorias"},
	"causa":                {Singular: "causa", Plural: "causas"},
	"divergencias":         {Singular: "campo divergente", Plural: "campos divergentes"},
}

// femininoRegistros: concordância (a tarefa, a lista, a pasta, a prioridade); o que não está aqui é masculino.
var femininoRegistros = map[string]bool{
	"tarefa": true, "pastas": true, "pasta": true, "listas": true, "lista": true, "prioridades": true,
	"prioridade": true, "situacaoResponsaveis": true, "situacaoPrazo": true, "situacao_prazo": true,
	"validacaoOperacional": true, "validacao_operacional": true, "categoria": true, "causa": true,
}

// origemRegistros entra na frase de campo inexistente ("não existe nos registros do ClickUp").
const origemRegistros = "do ClickUp"
