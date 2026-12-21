package registros

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

// maxCamposPedidos é o maxItems de "campos" no esquema do responder; o provedor pode não o impor.
const maxCamposPedidos = 20

// camposDisponiveis: a ordem fixa da frase de campo não resolvido (chaves de camposRegistros).
var camposDisponiveis = []string{"espaco", "lista", "pasta", "prazo", "responsaveis", "status", "prioridade",
	"validacaoOperacional"}

// pedidoDoEsquema é o que o código tira dos campos do responder: só as chaves que o vocabulário resolve. O nome que
// não resolve é texto do modelo (pode ser sinônimo de um campo real ou injeção): nunca vira falta nem é ecoado,
// só é contado (decisão 036, condição 1).
type pedidoDoEsquema struct {
	resolvidos    []string
	naoResolvidos int
	cortados      bool
}

func camposDoEsquema(entrada []byte) pedidoDoEsquema {
	var r struct {
		Campos []string `json:"campos"`
	}
	_ = json.Unmarshal(entrada, &r) // responder ilegível: nenhum campo pedido
	var p pedidoDoEsquema
	if len(r.Campos) > maxCamposPedidos {
		r.Campos, p.cortados = r.Campos[:maxCamposPedidos], true
	}
	for _, c := range r.Campos {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if k, ok := chaveDoCampo(normalizar(c)); ok {
			p.resolvidos = juntar(p.resolvidos, []string{k}) // ID e título voltam com chave vazia: sempre mostrados
			continue
		}
		p.naoResolvidos++
	}
	return p
}

// anotacoes registra o corte e o não resolvido sem o texto pedido.
func (p pedidoDoEsquema) anotacoes() []fatos.Anotacao {
	var an []fatos.Anotacao
	if p.cortados {
		an = append(an, fatos.Anotacao{Motivo: "campos_cortados"})
	}
	if p.naoResolvidos > 0 {
		an = append(an, fatos.Anotacao{Motivo: "campo_nao_resolvido"})
	}
	return an
}

// FraseCampoNaoResolvido é fixa: não repete o nome pedido nem nega que o dado exista; só lista os campos do vocabulário.
var FraseCampoNaoResolvido = "Um dos dados pedidos não corresponde a nenhum campo destes registros. Os campos disponíveis são: " +
	listaDeCampos() + "."

func listaDeCampos() string {
	nomes := make([]string, 0, len(camposDisponiveis))
	for _, k := range camposDisponiveis {
		n := camposRegistros[k]
		if normalizar(n.Plural) == k && n.Plural != n.Singular {
			nomes = append(nomes, n.Plural)
			continue
		}
		nomes = append(nomes, n.Singular)
	}
	return juntarNomes(nomes)
}

func juntarNomes(vs []string) string {
	return strings.Join(vs[:len(vs)-1], ", ") + " e " + vs[len(vs)-1]
}

// comCampoNaoResolvido põe a frase como aviso da primeira evidência com resultado: sai com o [n] dela, uma vez só.
func comCampoNaoResolvido(evs []fatos.Evidencia, p pedidoDoEsquema) []fatos.Evidencia {
	if p.naoResolvidos == 0 {
		return evs
	}
	for i, e := range evs {
		if e.Recusa == nil && e.Tipo != fatos.TipoAmbiguidade {
			evs[i].Avisos = juntar(slices.Clone(e.Avisos), []string{FraseCampoNaoResolvido})
			return evs
		}
	}
	return evs
}
