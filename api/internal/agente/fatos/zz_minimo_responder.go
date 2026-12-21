package fatos

// MÍNIMO PARA COMPILAR (p2-ligacao): substituído na integração pelo responder.go do dono (fatos-responder). Apagar.

import (
	"encoding/json"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// FerramentaResponder é a ferramenta interna que encerra o laço (decisão 036, seção d).
var FerramentaResponder = ia.Ferramenta{Nome: "responder", Nivel: 1,
	Descricao: "Encerra a resposta: diga o ato, as fontes [n] que entram, os campos pedidos e, se quiser, uma interpretação sem dado.",
	Esquema: json.RawMessage(`{"type":"object","properties":{"ato":{"type":"string","enum":["responder","esclarecer","recusar"]},` +
		`"fontes":{"type":"array","items":{"type":"integer"}},"campos":{"type":"array","items":{"type":"string"}},` +
		`"candidatos":{"type":"array","items":{"type":"string"}},"interpretacao":{"type":"object","properties":{"tipo":` +
		`{"type":"string","enum":["leitura","sugestao"]},"texto":{"type":"string","maxLength":400}}}},"required":["ato"]}`)}

// LerResposta lê a entrada do responder; fonte inexistente sai e é anotada.
func LerResposta(args []byte, evs []Evidencia) (Resposta, []Anotacao) {
	var r Resposta
	var e struct {
		Ato           string         `json:"ato"`
		Fontes        []int          `json:"fontes"`
		Campos        []string       `json:"campos"`
		Candidatos    []string       `json:"candidatos"`
		Interpretacao *Interpretacao `json:"interpretacao"`
	}
	if json.Unmarshal(args, &e) != nil || !slices.Contains([]string{AtoResponder, AtoEsclarecer, AtoRecusar}, e.Ato) {
		return Resposta{}, []Anotacao{{Motivo: "responder_invalido"}}
	}
	var an []Anotacao
	r = Resposta{Ato: e.Ato, Campos: e.Campos, Candidatos: e.Candidatos, Interpretacao: e.Interpretacao}
	for _, n := range e.Fontes {
		if n < 1 || n > len(evs) {
			an = append(an, Anotacao{Motivo: "fonte_inexistente"})
			continue
		}
		r.Fontes = append(r.Fontes, n)
	}
	return r, an
}

// ConferirInterpretacao aqui reprova tudo: o mínimo não deixa passar texto livre.
func ConferirInterpretacao(_ Interpretacao, _ []Evidencia) (bool, string) {
	return false, "conferencia_minima"
}
