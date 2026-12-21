package registros

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// instrucaoAoModelo: o erro é um pedido de correção ao modelo (entrada fora do esquema, cursor, permissões mudaram),
// não uma resposta à pessoa. Não houve consulta, então não vira evidência: na rodada 2 (45#6) a primeira chamada com
// agruparPor malformado virava "Falha técnica" ao lado da contagem certa da segunda.
func instrucaoAoModelo(r ia.Resultado) bool {
	if !r.Erro {
		return false
	}
	frase, _, _ := strings.Cut(r.Conteudo, "\n")
	for _, p := range []string{PrefixoSemPermissao, PrefixoSemInformacao, PrefixoFalhaTecnica, TextoDesligada} {
		if strings.HasPrefix(frase, p) {
			return false
		}
	}
	_, amb := ambiguo(frase)
	return !amb
}

// comRecusaDoRastreio: a quem não é admin, o pedido de rastreio da fotografia é recusado mesmo que o modelo não tenha
// chamado rastrear_fotografia (a mesma regra de conferida no caminho de hoje, 21#8). A recusa é por papel; a parte de
// outra ferramenta só fica se o núcleo a provar independente (decisão 036, critério 3).
func comRecusaDoRastreio(evs []fatos.Evidencia, p sessao.Papel, ms []ia.Mensagem) []fatos.Evidencia {
	if p == sessao.Admin || !pedeRastreioDaFotografia(ultimaPergunta(ms)) ||
		slices.ContainsFunc(evs, func(e fatos.Evidencia) bool { return e.Ferramenta == RastrearFotografia.Nome && e.Recusa != nil }) {
		return evs
	}
	return append(evs, fatos.Evidencia{N: len(evs) + 1, Tipo: fatos.TipoRecusa, Dominio: dominioRegistros,
		Entidade: entidadeClickUp, Ferramenta: RastrearFotografia.Nome, Base: historico.BaseHistorico,
		Recusa: &fatos.Recusa{Classe: fatos.RecusaSemPermissao, Escopo: escopoDe(RastrearFotografia.Nome, ""),
			Frase: FraseSemPermissaoRastreio, PorPapel: true}})
}

// comAcervo leva ao caminho novo a regra de hoje (fraseDeAusencia): campo que não existe nos registros vem com a
// sugestão condicional do acervo. O campo inexistente é o que uma evidência provou (lacuna ou estado do item) ou um
// campo que o modelo pediu no responder e que não é campo do ClickUp; a frase vai como aviso de uma evidência com
// resultado, para sair uma vez só e depois dos fatos. pedido: no fallback, o modelo remeteu ao acervo ou a documento.
func comAcervo(evs []fatos.Evidencia, entrada []byte, pedido bool) []fatos.Evidencia {
	if !pedido && !slices.ContainsFunc(evs, campoInexistenteProvado) && !campoForaDoVocabulario(entrada) {
		return evs
	}
	for i, e := range evs {
		if e.Recusa == nil && e.Tipo != fatos.TipoAmbiguidade {
			evs[i].Avisos = juntar(slices.Clone(e.Avisos), []string{FraseAcervo})
			return evs
		}
	}
	return evs
}

func campoInexistenteProvado(e fatos.Evidencia) bool {
	if slices.ContainsFunc(e.Lacunas, func(l fatos.Lacuna) bool { return l.Classe == fatos.LacunaCampoInexistente }) {
		return true
	}
	return slices.ContainsFunc(e.Itens, func(it fatos.Item) bool {
		for _, c := range it.Campos {
			if c.Estado == fatos.EstadoInexistente {
				return true
			}
		}
		return false
	})
}

// camposDoItem são os nomes que o item tem fora de Campos (ID e título): pedi-los não é pedir campo inexistente.
var camposDoItem = []string{"id", "ids", "idExterno", "titulo", "título"}

func campoForaDoVocabulario(entrada []byte) bool {
	var r struct {
		Campos []string `json:"campos"`
	}
	_ = json.Unmarshal(entrada, &r) // responder ilegível: nenhum campo pedido
	return slices.ContainsFunc(r.Campos, func(c string) bool {
		c = strings.TrimSpace(c)
		_, campo := camposRegistros[c]
		_, dimensao := dimensoesRegistros[c]
		return c != "" && !campo && !dimensao && !slices.Contains(camposDoItem, c)
	})
}
