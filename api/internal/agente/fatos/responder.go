package fatos

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// FerramentaResponder é a ferramenta interna que encerra o turno (decisão 036, item d): o modelo escolhe o que
// mostrar e o código escreve os fatos. Só do agente, sem rota nem x-agente.
var FerramentaResponder = ia.Ferramenta{
	Nivel: 1,
	Nome:  "responder",
	Descricao: "Encerra a resposta. Você não escreve fatos: o sistema escreve cada número, nome, data e ausência a partir " +
		"das consultas. Indique o ato (responder; esclarecer, quando uma consulta devolveu ambiguidade ou valores; " +
		"recusar, só para repassar recusa que uma ferramenta deu), as fontes (os [n] das consultas que entram, na " +
		"ordem), os campos pedidos e, em esclarecer, os candidatos devolvidos; acervo true quando o pedido também envolve o conteúdo de um documento. A interpretação é opcional e você não " +
		"escreve texto nela: escolha um modelo e a fonte (um [n] entre as fontes escolhidas); o sistema escreve a " +
		"frase e a omite se a consulta não a sustenta. Modelos: concentracao, quando uma contagem agrupada tem um " +
		"grupo maior que a soma dos outros; equilibrio, quando todos os grupos de uma contagem agrupada têm o mesmo " +
		"total; redistribuir, como concentracao, mas agrupada por pessoa; preencher_campo, com registro (o ID de um " +
		"item da lista) e campo, quando esse campo do item está vazio; acompanhar_prazo, com registro e campo, " +
		"quando esse campo de prazo do item tem data",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["ato","fontes"],"properties":{
"ato":{"type":"string","enum":["responder","esclarecer","recusar"]},
"fontes":{"type":"array","maxItems":20,"items":{"type":"integer","minimum":1}},
"campos":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":60}},
"candidatos":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
"acervo":{"type":"boolean"},
"interpretacao":{"type":"object","additionalProperties":false,"required":["modelo","fonte"],"properties":{
	"modelo":{"type":"string","enum":["concentracao","equilibrio","redistribuir","preencher_campo","acompanhar_prazo"]},
	"fonte":{"type":"integer","minimum":1},
	"registro":{"type":"string","maxLength":60},
	"campo":{"type":"string","maxLength":60}}}}}`),
}

type respostaLida struct {
	Ato           string   `json:"ato"`
	Fontes        []int    `json:"fontes"`
	Campos        []string `json:"campos"`
	Candidatos    []string `json:"candidatos"`
	Acervo        bool     `json:"acervo"`
	Interpretacao *struct {
		Modelo   string `json:"modelo"`
		Fonte    int    `json:"fonte"`
		Registro string `json:"registro"`
		Campo    string `json:"campo"`
	} `json:"interpretacao"`
}

// LerResposta lê a chamada de responder contra as evidências do turno. Nunca falha: o que não confere é descartado e
// anotado, e o que falta cai no padrão seguro (ato responder com todas as fontes, como o fallback de Compor).
// A interpretação só passa pela leitura estrutural aqui; a pré-condição de cada modelo é conferida em Compor.
func LerResposta(args []byte, evs []Evidencia) (Resposta, []Anotacao) {
	var l respostaLida
	var an []Anotacao
	if err := json.Unmarshal(args, &l); err != nil {
		return Resposta{Ato: AtoResponder, Fontes: todasAsFontes(evs)}, []Anotacao{{Motivo: "esquema_invalido"}}
	}
	r := Resposta{Ato: l.Ato}
	switch l.Ato {
	case AtoResponder, AtoEsclarecer, AtoRecusar:
	default:
		r.Ato = AtoResponder
		an = append(an, Anotacao{Motivo: "ato_desconhecido"})
	}
	r.Fontes, an = lerFontes(l.Fontes, evs, an)
	r.Campos, an = lerCampos(l.Campos, evs, an)
	r, an = lerAto(r, l.Candidatos, evs, an)
	r.Acervo = l.Acervo
	if l.Interpretacao != nil {
		li := l.Interpretacao
		r.Interpretacao, an = lerInterpretacao(Interpretacao{Modelo: li.Modelo, Fonte: li.Fonte,
			Registro: strings.TrimSpace(li.Registro), Campo: strings.TrimSpace(li.Campo)}, r.Fontes, an)
	}
	return r, an
}

func todasAsFontes(evs []Evidencia) []int {
	ns := make([]int, 0, len(evs))
	for _, e := range evs {
		ns = append(ns, e.N)
	}
	return ns
}

// lerFontes: fonte que não existe sai; repetida vale uma vez; sem nenhuma, todas, como no fallback.
func lerFontes(pedidas []int, evs []Evidencia, an []Anotacao) ([]int, []Anotacao) {
	var out []int
	for _, n := range pedidas {
		switch {
		case !slices.ContainsFunc(evs, func(e Evidencia) bool { return e.N == n }):
			an = append(an, Anotacao{Motivo: "fonte_inexistente", Detalhe: strconv.Itoa(n)})
		case slices.Contains(out, n):
			an = append(an, Anotacao{Motivo: "fonte_repetida", Detalhe: strconv.Itoa(n)})
		default:
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		an = append(an, Anotacao{Motivo: "fontes_vazias"})
		out = todasAsFontes(evs)
	}
	return out, an
}

// maxCampos é o maxItems de "campos" no esquema do responder: o provedor pode não o impor, então o código corta.
const maxCampos = 20

// lerCampos: só campos que algum item ou alguma lacuna das evidências tem; o resto sai e o tipo usa o padrão.
func lerCampos(pedidos []string, evs []Evidencia, an []Anotacao) ([]string, []Anotacao) {
	if len(pedidos) > maxCampos {
		pedidos = pedidos[:maxCampos]
		an = append(an, Anotacao{Motivo: "campos_cortados"})
	}
	var out []string
	for i, c := range pedidos {
		c = strings.TrimSpace(c)
		switch {
		case !campoConhecido(c, evs):
			an = append(an, Anotacao{Motivo: "campo_desconhecido", Detalhe: strconv.Itoa(i)})
		case !slices.Contains(out, c):
			out = append(out, c)
		}
	}
	return out, an
}

func campoConhecido(c string, evs []Evidencia) bool {
	if c == "" {
		return false
	}
	for _, e := range evs {
		if c == CampoSoIdentificacao && len(e.Itens) > 0 {
			return true
		}
		if slices.ContainsFunc(e.Lacunas, func(l Lacuna) bool { return l.Campo == c }) {
			return true
		}
		if slices.ContainsFunc(e.Itens, func(it Item) bool { _, ok := it.Campos[c]; return ok }) {
			return true
		}
	}
	return false
}
