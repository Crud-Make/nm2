package registros

import (
	"encoding/json"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

// campoDoItem liga o campo da evidência à chave JSON do item exibido (exibir.go, historico.ItemRegistro) e à coluna
// do arquivo do ClickUp que a carga anota em camposAusentes quando a linha não a tinha (integridade_lote.go).
type campoDoItem struct {
	nome, chave, coluna string
}

var camposTexto = []campoDoItem{
	{"status", "statusHistorico", "status_historico"},
	{"prioridade", "prioridadeHistorica", "prioridade_historica"},
	{"lista", "lista", "lista"},
	{"espaco", "espaco", "espaco"},
	{"pasta", "pasta", "pasta"},
	{"arquivada", "arquivadaHistorico", "arquivada_historico"},
	{"validacaoOperacional", "validacaoOperacional", "validacao_operacional"},
}

// campoData usa as chaves de chavesDoPrazo/chavesDoInicio (exibir.go): o instante, a data exibida e o texto que não
// é data (R3#29: o prazo de c04 é texto e não pode virar "sem prazo").
type campoData struct {
	nome, em, exibido, naoData, coluna string
}

var camposData = []campoData{
	{"prazo", "prazoEm", "prazoExibido", "prazoTextoNaoData", "prazo_historico"},
	{"inicio", "inicioEm", "inicioExibido", "inicioTextoNaoData", "inicio_historico"},
}

// itemDe lê um item exibido: todo campo sai com estado, e o título é dado (vai intacto, sem interpretação).
func itemDe(m map[string]json.RawMessage) fatos.Item {
	var it fatos.Item
	var ausentes []string
	_ = json.Unmarshal(m["idExterno"], &it.ID)
	_ = json.Unmarshal(m["titulo"], &it.Titulo)
	_ = json.Unmarshal(m["camposAusentes"], &ausentes) // sem a chave, nenhum campo é dado como inexistente
	falta := map[string]bool{}
	for _, a := range ausentes {
		falta[a] = true
	}
	it.Campos = map[string]fatos.Campo{}
	for _, c := range camposTexto {
		it.Campos[c.nome] = campoTexto(m, c.chave, falta[c.coluna])
	}
	for _, c := range camposData {
		it.Campos[c.nome] = campoDeData(m, c, falta[c.coluna])
	}
	it.Campos["responsaveis"] = campoLista(m, "responsaveis", falta["responsaveis_historicos"])
	return it
}

func campoTexto(m map[string]json.RawMessage, chave string, inexistente bool) fatos.Campo {
	raw, veio := m[chave]
	var s *string
	switch {
	case inexistente:
		return fatos.Campo{Estado: fatos.EstadoInexistente}
	case !veio:
		return fatos.Campo{Estado: fatos.EstadoNaoRetornado}
	case json.Unmarshal(raw, &s) != nil || s == nil || *s == "":
		return fatos.Campo{Estado: fatos.EstadoNulo}
	}
	return fatos.Campo{Estado: fatos.EstadoPreenchido, Texto: s}
}

func campoLista(m map[string]json.RawMessage, chave string, inexistente bool) fatos.Campo {
	raw, veio := m[chave]
	var l []string
	switch {
	case inexistente:
		return fatos.Campo{Estado: fatos.EstadoInexistente}
	case !veio:
		return fatos.Campo{Estado: fatos.EstadoNaoRetornado}
	case json.Unmarshal(raw, &l) != nil || l == nil:
		return fatos.Campo{Estado: fatos.EstadoNulo}
	case len(l) == 0:
		return fatos.Campo{Estado: fatos.EstadoListaVazia}
	}
	return fatos.Campo{Estado: fatos.EstadoPreenchido, Lista: l}
}

// campoDeData: o item exibido omite a data exibida e o texto sem data quando vazios, então só a chave do instante
// prova que o campo veio.
func campoDeData(m map[string]json.RawMessage, c campoData, inexistente bool) fatos.Campo {
	raw, veio := m[c.em]
	var em *time.Time
	var exibido, naoData *string
	_ = json.Unmarshal(m[c.exibido], &exibido)
	_ = json.Unmarshal(m[c.naoData], &naoData)
	switch {
	case inexistente:
		return fatos.Campo{Estado: fatos.EstadoInexistente}
	case !veio:
		return fatos.Campo{Estado: fatos.EstadoNaoRetornado}
	case json.Unmarshal(raw, &em) == nil && em != nil:
		l := em.In(fusoExibido)
		return fatos.Campo{Estado: fatos.EstadoPreenchido, Texto: exibido, Instante: em, ComHora: l.Hour() != 0 || l.Minute() != 0}
	case naoData != nil:
		return fatos.Campo{Estado: fatos.EstadoTextoNaoData, Texto: naoData}
	}
	return fatos.Campo{Estado: fatos.EstadoNulo}
}

// ordemDosFiltros é a ordem fixa dos filtros na evidência (a mesma do esquema da consulta, ferramentas.go).
var ordemDosFiltros = []string{"espacos", "pastas", "listas", "status", "prioridades", "responsaveis",
	"situacaoResponsaveis", "situacaoPrazo", "prazo.de", "prazo.ate", "inicio.de", "inicio.ate", "arquivada",
	"validacaoOperacional", "ids"}

// filtrosDe: com filtrosAplicados (contagem), os nomes são os que o módulo resolveu; sem eles (página), os da entrada
// validada. O período sai sempre como pedido (o módulo guarda o instante exclusivo do dia seguinte).
func filtrosDe(f *filtros, aplicados map[string]any) []fatos.Filtro {
	v := map[string][]string{}
	if f != nil {
		so := *f
		so.Prazo, so.Inicio = nil, nil
		b, _ := json.Marshal(so) // struct de listas sempre se codifica
		_ = json.Unmarshal(b, &v)
		v["prazo.de"], v["prazo.ate"] = datasDe(f.Prazo)
		v["inicio.de"], v["inicio.ate"] = datasDe(f.Inicio)
	}
	if aplicados != nil {
		var a filtroAplicado
		b, _ := json.Marshal(aplicados) // veio de JSON: sempre se codifica
		_ = json.Unmarshal(b, &a)
		for _, d := range ordemDosFiltros {
			if d != "prazo.de" && d != "prazo.ate" && d != "inicio.de" && d != "inicio.ate" {
				v[d] = a.valores(d)
			}
		}
	}
	var out []fatos.Filtro
	for _, d := range ordemDosFiltros {
		if len(v[d]) > 0 {
			out = append(out, fatos.Filtro{Dimensao: d, Valores: v[d]})
		}
	}
	return out
}

// filtroAplicado espelha as chaves de filtrosAplicados do módulo (historico.filtroResolvido).
type filtroAplicado struct {
	Textos       map[string][]string `json:"textos"`
	Responsaveis []string            `json:"responsaveis"`
	SitResp      []string            `json:"situacaoResponsaveis"`
	SitPrazo     []string            `json:"situacaoPrazo"`
	IDs          []string            `json:"ids"`
}

func (a filtroAplicado) valores(d string) []string {
	switch d {
	case "responsaveis":
		return a.Responsaveis
	case "situacaoResponsaveis":
		return a.SitResp
	case "situacaoPrazo":
		return a.SitPrazo
	case "ids":
		return a.IDs
	}
	return a.Textos[d]
}

func datasDe(i *intervalo) ([]string, []string) {
	if i == nil {
		return nil, nil
	}
	return naoVazio(i.De), naoVazio(i.Ate)
}

func naoVazio(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}
