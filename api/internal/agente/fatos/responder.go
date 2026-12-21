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
		"ordem), os campos pedidos e, em esclarecer, os candidatos devolvidos. A interpretação é opcional, até 400 " +
		"caracteres, sem rótulo: uma leitura do que os fatos mostram ou uma sugestão, sem algarismo, número por " +
		"extenso, data, dia, mês, prazo vencido, ausência, recusa, hash nem nome que não esteja nas consultas; " +
		"comece a frase por artigo ou verbo e cite só nomes que as consultas devolveram",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["ato","fontes"],"properties":{
"ato":{"type":"string","enum":["responder","esclarecer","recusar"]},
"fontes":{"type":"array","maxItems":20,"items":{"type":"integer","minimum":1}},
"campos":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":60}},
"candidatos":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
"interpretacao":{"type":"object","additionalProperties":false,"required":["tipo","texto"],"properties":{
	"tipo":{"type":"string","enum":["leitura","sugestao"]},
	"texto":{"type":"string","maxLength":400}}}}}`),
}

type respostaLida struct {
	Ato           string   `json:"ato"`
	Fontes        []int    `json:"fontes"`
	Campos        []string `json:"campos"`
	Candidatos    []string `json:"candidatos"`
	Interpretacao *struct {
		Tipo  string `json:"tipo"`
		Texto string `json:"texto"`
	} `json:"interpretacao"`
}

// LerResposta lê a chamada de responder contra as evidências do turno. Nunca falha: o que não confere é descartado e
// anotado, e o que falta cai no padrão seguro (ato responder com todas as fontes, como o fallback de Compor).
// conhecidos são os valores conhecidos do domínio (nomes, status, prioridades), repassados a ConferirInterpretacao.
func LerResposta(args []byte, evs []Evidencia, conhecidos ...string) (Resposta, []Anotacao) {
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
	if l.Interpretacao != nil {
		r.Interpretacao, an = lerInterpretacao(Interpretacao{Tipo: l.Interpretacao.Tipo, Texto: l.Interpretacao.Texto},
			escolhidas(r.Fontes, evs), an, conhecidos)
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

func escolhidas(fontes []int, evs []Evidencia) []Evidencia {
	var out []Evidencia
	for _, n := range fontes {
		if i := slices.IndexFunc(evs, func(e Evidencia) bool { return e.N == n }); i >= 0 {
			out = append(out, evs[i])
		}
	}
	return out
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
		if slices.ContainsFunc(e.Lacunas, func(l Lacuna) bool { return l.Campo == c }) {
			return true
		}
		if slices.ContainsFunc(e.Itens, func(it Item) bool { _, ok := it.Campos[c]; return ok }) {
			return true
		}
	}
	return false
}
