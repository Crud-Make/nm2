package acao

import (
	"slices"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// AlvoAmbos é o da ação que serve à regra de conversa e à de tarefa (avisar_sistema).
const AlvoAmbos gatilho.Alvo = "ambos"

// Campo é um campo da ação na tela: a propriedade em Config, o seletor (CampoAcaoCatalogoAutomacao.tipo) e se é
// obrigatório ao salvar.
type Campo struct {
	Nome        string
	Tipo        string
	Obrigatorio bool
}

// Definicao é o que o motor sabe de uma ação: o rótulo da tela, o alvo e os campos. O catálogo (spec 055-E3) sai daqui.
type Definicao struct {
	Tipo   string
	Rotulo string
	Alvo   gatilho.Alvo
	Campos []Campo
}

// definicoes é o registro das ações; a ordem é a do contrato (TipoAcaoAutomacao).
var definicoes = []Definicao{
	{MandarMensagem, "Mandar mensagem", gatilho.AlvoConversa, []Campo{{"texto", "texto", true}, {"templateId", "template", true}}},
	{PorEtiqueta, "Pôr etiqueta", gatilho.AlvoConversa, []Campo{{"etiquetas", "etiquetas", true}}},
	{DeixarNota, "Deixar nota", gatilho.AlvoConversa, []Campo{{"nota", "texto", true}}},
	{PassarHumano, "Passar para humano", gatilho.AlvoConversa, []Campo{{"motivo", "texto", true}}},
	{AvisarSistema, "Avisar outro sistema", AlvoAmbos, []Campo{{"destinoId", "destino", true}}},
	{MudarStatus, "Mudar status", gatilho.AlvoTarefa, []Campo{{"statusId", "status", true}}},
	// usuarioIds vazia só no substituir, que tira todos.
	{DefinirResponsavel, "Definir responsável", gatilho.AlvoTarefa, []Campo{{"modo", "modo", true}, {"usuarioIds", "pessoas", false}}},
	{DefinirPrioridade, "Definir prioridade", gatilho.AlvoTarefa, []Campo{{"prioridade", "prioridade", true}}},
	{Comentar, "Comentar", gatilho.AlvoTarefa, []Campo{{"texto", "texto", true}}},
	{MoverLista, "Mover para outra lista", gatilho.AlvoTarefa, []Campo{{"listaId", "lista", true}}},
	{PorTag, "Pôr tag", gatilho.AlvoTarefa, []Campo{{"tagId", "tag", true}}},
	{TirarTag, "Tirar tag", gatilho.AlvoTarefa, []Campo{{"tagId", "tag", true}}},
	{Triar, "Triar", gatilho.AlvoTarefa, []Campo{{"candidatos", "pessoas", true}, {"criterio", "criterio", true},
		{"prioridade", "prioridade", false}, {"prazoDiasUteis", "numero", false}}},
	{MandarParaSprintAtual, "Mandar para a sprint atual", gatilho.AlvoTarefa, []Campo{{"pastaId", "lista", true}}},
}

// Definicoes é o registro inteiro, na ordem do contrato, para o catálogo da tela.
func Definicoes() []Definicao {
	todas := slices.Clone(definicoes)
	for i := range todas {
		todas[i].Campos = slices.Clone(todas[i].Campos)
	}
	return todas
}

// alvoDe é o alvo do registro; ok false é tipo desconhecido.
func alvoDe(tipo string) (gatilho.Alvo, bool) {
	i := slices.IndexFunc(definicoes, func(d Definicao) bool { return d.Tipo == tipo })
	if i < 0 {
		return "", false
	}
	return definicoes[i].Alvo, true
}
