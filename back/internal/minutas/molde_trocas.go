package minutas

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Tetos do contrato (AlteracaoMolde) e do que vai à IA: até 500 alterações, 2000 caracteres antes e depois, e os
// parágrafos do modelo até 200 mil caracteres (a conta de bolso de 4 por token deixa folga no contexto).
const (
	maxAlteracoesMolde = 500
	maxTextoAlteracao  = 2000
	maxCharsMolde      = 200_000
)

// Motivos do Molde que o advogado lê na minuta.
const (
	motivoTrocasInvalidas motivoFalha = "A IA devolveu as trocas do Molde fora do formato; tente de novo."
	motivoMoldeGrande     motivoFalha = "O modelo é grande demais para o Molde; use a aderência Rigoroso ou um modelo menor."
)

// AlteracaoMolde é o que a IA trocou no .docx do modelo (contrato AlteracaoMolde); conferir = não deu para trocar com
// segurança e o arquivo ficou como estava. Antes é o trecho como está no modelo.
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

// lerTrocas lê o primeiro objeto JSON da resposta (com texto ou cerca de código em volta) e corta no teto do contrato.
func lerTrocas(resposta string) ([]trocaIA, error) {
	i := strings.IndexByte(resposta, '{')
	if i < 0 {
		return nil, motivoTrocasInvalidas
	}
	var r struct {
		Trocas []trocaIA `json:"trocas"`
	}
	if err := json.NewDecoder(strings.NewReader(resposta[i:])).Decode(&r); err != nil || r.Trocas == nil {
		return nil, motivoTrocasInvalidas
	}
	if len(r.Trocas) > maxAlteracoesMolde {
		r.Trocas = r.Trocas[:maxAlteracoesMolde]
	}
	return r.Trocas, nil
}

// aplicarTrocas restaura a tarja em cada troca e aplica as alterações; devolve também as edições da versão.
func aplicarTrocas(ps []*paragrafoMolde, trocas []trocaIA, devolver func(string) string) ([]AlteracaoMolde, map[int][]edicao) {
	alts := make([]AlteracaoMolde, len(trocas))
	for i, t := range trocas {
		alts[i] = AlteracaoMolde{Paragrafo: t.Paragrafo, Antes: devolver(t.Trecho), Depois: devolver(t.Novo)}
	}
	return aplicarAlteracoes(ps, alts)
}

// aplicarAlteracoes resolve cada alteração no texto original do parágrafo (a mesma conta na geração e no export): a
// que não cabe no contrato, não é achada, sobrepõe outra, pega tabulação ou cai em parágrafo travado volta com
// conferir. Devolve, por parágrafo, as edições da versão (trocas e as marcas [CONFERIR]).
func aplicarAlteracoes(ps []*paragrafoMolde, alts []AlteracaoMolde) ([]AlteracaoMolde, map[int][]edicao) {
	arquivo, versao := map[int][]edicao{}, map[int][]edicao{}
	out := make([]AlteracaoMolde, 0, len(alts))
	for _, a := range alts {
		a.Conferir = true
		if n := a.Paragrafo; cabeNoContrato(a) && n <= len(ps) {
			p, texto := ps[n-1], ps[n-1].texto()
			if ini, fim, ok := localizar(texto, a.Antes, versao[n]); ok {
				a.Antes = texto[ini:fim]
				a.Conferir = p.travado || p.cruzaSeparador(ini, fim)
				e := edicao{ini: ini, fim: fim, novo: a.Depois}
				if a.Conferir {
					e.novo = "[CONFERIR: " + a.Antes + "]"
				} else {
					arquivo[n] = append(arquivo[n], e)
				}
				versao[n] = append(versao[n], e)
			}
		}
		a.Paragrafo, a.Antes, a.Depois = max(a.Paragrafo, 1), cortar(a.Antes, maxTextoAlteracao), cortar(a.Depois, maxTextoAlteracao)
		out = append(out, a)
	}
	for n, eds := range arquivo {
		ps[n-1].aplicar(eds)
	}
	return out, versao
}

func cabeNoContrato(a AlteracaoMolde) bool {
	return a.Paragrafo >= 1 && utf8.RuneCountInString(a.Antes) <= maxTextoAlteracao && utf8.RuneCountInString(a.Depois) <= maxTextoAlteracao
}

// listarParagrafos numera os parágrafos para a IA; o travado vai marcado "não alterar". Passou do teto, falha.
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
		if b.Len() > maxCharsMolde {
			return "", motivoMoldeGrande
		}
	}
	return b.String(), nil
}

// documentoMolde é a versão 1: o texto do documento novo, um parágrafo do TipTap por parágrafo do .docx, com o trecho
// que ficou para conferir marcado [CONFERIR] no lugar dele.
func documentoMolde(ps []*paragrafoMolde, versao map[int][]edicao) No {
	doc := No{Type: "doc", Content: make([]No, 0, max(len(ps), 1))}
	for _, p := range ps {
		par := No{Type: "paragraph"}
		if t := textoEditado(p.texto(), versao[p.numero]); t != "" {
			par.Content = []No{{Type: "text", Text: t}}
		}
		doc.Content = append(doc.Content, par)
	}
	if len(doc.Content) == 0 {
		doc.Content = append(doc.Content, No{Type: "paragraph"})
	}
	return doc
}
