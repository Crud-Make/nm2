package minutas

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Tetos do contrato (AlteracaoMolde): até 500 alterações, 2000 caracteres antes e depois.
const (
	maxAlteracoesMolde = 500
	maxTextoAlteracao  = 2000
)

// motivoTrocasInvalidas é a resposta da IA fora do JSON pedido.
const motivoTrocasInvalidas motivoFalha = "A IA devolveu as trocas do Molde fora do formato; tente de novo."

// AlteracaoMolde é o que a IA trocou no .docx do modelo (contrato AlteracaoMolde); conferir = não deu para trocar com
// segurança e o arquivo ficou como estava.
type AlteracaoMolde struct {
	Paragrafo int    `json:"paragrafo"`
	Antes     string `json:"antes"`
	Depois    string `json:"depois"`
	Conferir  bool   `json:"conferir"`
}

// trocaIA é uma troca na resposta da IA, ainda com os marcadores da tarja.
type trocaIA struct {
	Paragrafo int    `json:"paragrafo"`
	Trecho    string `json:"trecho"`
	Novo      string `json:"novo"`
}

// lerTrocas lê o JSON da IA (com ou sem a cerca de código) e corta no teto do contrato.
func lerTrocas(resposta string) ([]trocaIA, error) {
	s := strings.TrimSpace(resposta)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "```json"), "```")
	s = strings.TrimSpace(strings.TrimSuffix(s, "```"))
	var r struct {
		Trocas []trocaIA `json:"trocas"`
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, motivoTrocasInvalidas
	}
	if len(r.Trocas) > maxAlteracoesMolde {
		r.Trocas = r.Trocas[:maxAlteracoesMolde]
	}
	return r.Trocas, nil
}

// aplicarTrocas restaura a tarja em cada troca e a aplica no parágrafo; a que não cabe no contrato ou não dá para
// aplicar com segurança volta com conferir.
func aplicarTrocas(ps []*paragrafoMolde, trocas []trocaIA, devolver func(string) string) []AlteracaoMolde {
	out := make([]AlteracaoMolde, 0, len(trocas))
	for _, t := range trocas {
		a := AlteracaoMolde{Paragrafo: t.Paragrafo, Antes: devolver(t.Trecho), Depois: devolver(t.Novo)}
		a.Conferir = !cabeNoContrato(a) || !trocarNo(ps, a)
		if a.Conferir {
			a.Paragrafo, a.Antes, a.Depois = max(a.Paragrafo, 1), cortar(a.Antes, maxTextoAlteracao), cortar(a.Depois, maxTextoAlteracao)
		}
		out = append(out, a)
	}
	return out
}

func cabeNoContrato(a AlteracaoMolde) bool {
	return a.Paragrafo >= 1 && utf8.RuneCountInString(a.Antes) <= maxTextoAlteracao && utf8.RuneCountInString(a.Depois) <= maxTextoAlteracao
}

// trocarNo aplica a alteração no parágrafo dela; número fora do corpo é falso.
func trocarNo(ps []*paragrafoMolde, a AlteracaoMolde) bool {
	if a.Paragrafo < 1 || a.Paragrafo > len(ps) {
		return false
	}
	return ps[a.Paragrafo-1].trocar(a.Antes, a.Depois)
}

// listarParagrafos numera os parágrafos para a IA; o travado vai marcado "não alterar".
func listarParagrafos(ps []*paragrafoMolde, tarjar func(string) (string, error)) (string, error) {
	var b strings.Builder
	for _, p := range ps {
		texto, err := tarjar(p.texto())
		if err != nil {
			return "", err
		}
		marca := ""
		if p.travado {
			marca = " (não alterar)"
		}
		fmt.Fprintf(&b, "[%d]%s %s\n", p.numero, marca, texto)
	}
	return b.String(), nil
}

// documentoMolde é a versão 1: o texto do documento novo, um parágrafo do TipTap por parágrafo do .docx, com o trecho
// que ficou para conferir marcado [CONFERIR].
func documentoMolde(ps []*paragrafoMolde, alts []AlteracaoMolde) No {
	textos := make([]string, len(ps))
	for i, p := range ps {
		textos[i] = p.texto()
	}
	for _, a := range alts {
		if a.Conferir && a.Paragrafo <= len(textos) && a.Antes != "" {
			textos[a.Paragrafo-1] = strings.Replace(textos[a.Paragrafo-1], a.Antes, "[CONFERIR: "+a.Antes+"]", 1)
		}
	}
	doc := No{Type: "doc", Content: make([]No, 0, len(textos))}
	for _, t := range textos {
		p := No{Type: "paragraph"}
		if t != "" {
			p.Content = []No{{Type: "text", Text: t}}
		}
		doc.Content = append(doc.Content, p)
	}
	return doc
}
