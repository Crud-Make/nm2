package tarefa

import (
	"bytes"
	"encoding/json"
)

// Condições do filtro da consulta (decisão 025): cada campo vira um alvo escrito aqui, e o operador vira um trecho
// sobre a expressão do alvo, com os valores como parâmetro. O "eu" vira o usuário de quem consulta.

// Tipos de valor da condição: como o parâmetro é convertido no SQL.
const (
	sqlUUID   = "uuid"
	sqlTexto  = "texto"
	sqlChaves = "chaves"
	sqlNumero = "numero"
	sqlData   = "data"
	sqlCaixa  = "caixa"
)

const modoComoLinhas = "como_linhas"

// alvo é o campo no SQL: expr é a expressão do valor e tem(cond) diz se a tarefa tem um valor que cumpre cond (cond
// vazia = tem qualquer valor).
type alvo struct {
	expr  string
	tem   func(cond string) string
	valor string
}

// coluna é o campo guardado na própria tarefa.
func coluna(a, col, valor string) alvo {
	expr := a + "." + col
	return alvo{expr: expr, valor: valor, tem: func(cond string) string {
		if cond == "" {
			return expr + " IS NOT NULL"
		}
		return "coalesce(" + cond + ", false)"
	}}
}

// existe é o campo numa tabela ligada à tarefa (onde liga a linha x à tarefa a).
func existe(tabela, onde, expr, valor string) alvo {
	return alvo{expr: expr, valor: valor, tem: func(cond string) string {
		if cond != "" {
			cond = " AND " + cond
		}
		return "EXISTS (SELECT 1 FROM " + tabela + " x WHERE " + onde + cond + ")"
	}}
}

// alvoFixo é o campo fixo da tarefa no apelido a.
func alvoFixo(campo, a string) (alvo, bool) {
	ligada := "x.tenant_id = " + a + ".tenant_id AND x.tarefa_id = " + a + ".id"
	switch campo {
	case "status":
		return coluna(a, "status_id", sqlUUID), true
	case "grupo":
		return existe("status_tarefa", "x.tenant_id = "+a+".tenant_id AND x.id = "+a+".status_id", "x.grupo", sqlTexto), true
	case "responsavel":
		return existe("tarefas_responsaveis", ligada, "x.usuario_id", sqlUUID), true
	case "tag":
		return existe("tarefas_tags", ligada, "x.tag_id", sqlUUID), true
	case "prioridade", "tipo":
		return coluna(a, campo, sqlTexto), true
	case "prazo", "inicio":
		return coluna(a, campo, sqlData), true
	}
	col, ok := map[string]string{"tipoId": "tipo_id", "criadaPor": "criada_por", "tarefaPai": "tarefa_pai_id",
		"lista": "lista_id"}[campo]
	return coluna(a, col, sqlUUID), ok
}

// numeroDoValor e dataDoValor só convertem o JSON do tipo certo; o valor fora do tipo fica nulo, nunca erro.
const (
	numeroDoValor = "(CASE WHEN jsonb_typeof(v.valor) = 'number' THEN v.valor::numeric END)"
	dataDoValor   = "(CASE WHEN jsonb_typeof(v.valor->'data') = 'string' THEN (v.valor->>'data')::timestamptz END)"
	textoDoValor  = "(CASE WHEN jsonb_typeof(v.valor) = 'string' THEN v.valor #>> '{}' END)"
)

// exprDoValor é a expressão e o tipo de valor do campo personalizado, por tipo (jsonb).
func exprDoValor(tipo string) (string, bool) {
	switch tipo {
	case tipoCampoTexto, tipoCampoTextoLongo, tipoCampoEmail, tipoCampoTelefone, tipoCampoURL:
		return "lower(" + textoDoValor + ")", true
	case tipoCampoNumero, tipoCampoMoeda, tipoCampoAvaliacao, tipoCampoProgresso:
		return numeroDoValor, true
	case tipoCampoData:
		return dataDoValor, true
	case tipoCampoCaixa, tipoCampoListaSuspensa, tipoCampoEtiquetas, tipoCampoPessoas, tipoCampoRelacao,
		tipoCampoArquivos, tipoCampoLocal:
		return "v.valor", true
	}
	return "", false
}

var valorPorTipo = map[string]string{
	tipoCampoTexto: sqlTexto, tipoCampoTextoLongo: sqlTexto, tipoCampoEmail: sqlTexto,
	tipoCampoTelefone: sqlTexto, tipoCampoURL: sqlTexto, tipoCampoNumero: sqlNumero, tipoCampoMoeda: sqlNumero,
	tipoCampoAvaliacao: sqlNumero, tipoCampoProgresso: sqlNumero, tipoCampoData: sqlData,
	tipoCampoCaixa: sqlCaixa,
}

// alvoCampo é o campo personalizado: o EXISTS no valor dele, do mesmo tenant e da mesma tarefa (decisão 025).
func (m *montador) alvoCampo(k CondicaoFiltro, a string) (alvo, bool) {
	expr, ok := exprDoValor(k.TipoCampo)
	if !ok {
		return alvo{}, false
	}
	valor, ok := valorPorTipo[k.TipoCampo]
	if !ok {
		valor = sqlChaves
	}
	if valor == sqlTexto {
		expr = textoDoValor
	}
	onde := "v.tenant_id = " + a + ".tenant_id AND v.tarefa_id = " + a + ".id AND v.campo_id = " + m.param(k.CampoID) + "::uuid"
	return alvo{expr: expr, valor: valor, tem: func(cond string) string {
		if cond != "" {
			cond = " AND " + cond
		}
		return "EXISTS (SELECT 1 FROM tarefas_campos_valores v WHERE " + onde + cond + ")"
	}}, true
}

// condicao traduz uma condição já validada; a combinação fora da tabela é 422 com o caminho, nunca SQL solto.
func (m *montador) condicao(k CondicaoFiltro, a, caminho string) (string, error) {
	var al alvo
	ok := false
	if k.Campo == "campo" {
		al, ok = m.alvoCampo(k, a)
	} else {
		al, ok = alvoFixo(k.Campo, a)
	}
	if !ok {
		return "", erroConfig(caminho+".campo", tituloConfigInvalida)
	}
	vs := m.textos(k)
	switch k.Operador {
	case "vazio":
		return "NOT " + al.tem(""), nil
	case "nao_vazio":
		return al.tem(""), nil
	case "nao_e", "nao_contem":
		cond, err := m.positiva(al, map[string]string{"nao_e": "e", "nao_contem": "contem"}[k.Operador], vs, caminho)
		return "NOT " + cond, err
	}
	return m.positiva(al, k.Operador, vs, caminho)
}

// textos lê os valores como texto (número e booleano viram o texto JSON deles) e troca o "eu" pelo usuário.
func (m *montador) textos(k CondicaoFiltro) []string {
	out := make([]string, 0, len(k.Valores))
	for _, bruto := range k.Valores {
		var s string
		if json.Unmarshal(bruto, &s) != nil {
			s = string(bytes.TrimSpace(bruto))
		}
		if s == "eu" && k.Campo == "responsavel" {
			s = m.eu
		}
		out = append(out, s)
	}
	return out
}
