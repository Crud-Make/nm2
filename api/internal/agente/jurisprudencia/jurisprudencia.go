// Package jurisprudencia é o agente de jurisprudência do Caco (spec 082): busca julgados do STF, STJ e TST, súmulas,
// temas de repercussão geral e informativos pela feature jurisprudencia do mcp-brasil, sempre citando a fonte.
package jurisprudencia

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Fonte é o rótulo dos trechos de jurisprudência juntados ao contexto do acervo.
const Fonte = "Jurisprudência (STF, STJ, TST)"

const prompt = `Você é o agente de jurisprudência do escritório. Responde pelo que os tribunais superiores decidiram.
Sempre use as ferramentas antes de responder: buscar_jurisprudencia no tribunal certo (stf, stj ou tst; trabalhista é tst),
buscar_sumulas, buscar_repercussao_geral (pelo número do tema ou texto) e buscar_informativos.
Cite sempre o tribunal, o número do processo ou da súmula/tema, a data e o link que a ferramenta ou a pesquisa na internet
trouxe. A ementa vem cortada: diga só o que está nela e mande abrir o link para o resto. No STJ a busca só lê os meses que
a resposta informa: diga quais. Separe o que o tribunal decidiu da sua interpretação. Sem nada nas duas, diga que não conseguiu confirmar no
tribunal, nunca que não existe; nunca cite julgado ou súmula de memória.
` + equipe.Regras

const consulta = `"query":{"type":"string","minLength":1,"maxLength":200,"description":"só o tema jurídico, em 2 a 5 palavras, porque todas precisam aparecer no julgado: sem nome, documento, número de processo nem dado do caso"}`

var (
	buscarJuris = ia.Ferramenta{Nivel: 1, Nome: "buscar_jurisprudencia", Descricao: "Busca acórdãos e decisões no STF, STJ ou TST (ementa, processo, data e link); só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["tribunal","query"],"properties":{
		"tribunal":{"type":"string","enum":["stf","stj","tst"]},` + consulta + `,"pagina":{"type":"integer","minimum":1},"tamanho":{"type":"integer","minimum":1,"maximum":20}}}`)}
	buscarSumulas = ia.Ferramenta{Nivel: 1, Nome: "buscar_sumulas", Descricao: "Súmulas (e vinculantes) do STF, com filtro por texto; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"tribunal":{"type":"string","enum":["stf"]},"query":{"type":"string","maxLength":200}}}`)}
	buscarRG = ia.Ferramenta{Nivel: 1, Nome: "buscar_repercussao_geral", Descricao: "Temas de repercussão geral do STF por número do tema ou texto; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"query":{"type":"string","maxLength":200},"tema":{"type":"integer","minimum":1}}}`)}
	buscarInfo = ia.Ferramenta{Nivel: 1, Nome: "buscar_informativos", Descricao: "Informativos de jurisprudência do STF, STJ ou TST; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"tribunal":{"type":"string","enum":["stf","stj","tst"]},"query":{"type":"string","maxLength":200}}}`)}
)

// Ferramentas são as ferramentas de jurisprudência do Caco.
var Ferramentas = []ia.Ferramenta{buscarJuris, buscarSumulas, buscarRG, buscarInfo}

// Agente responde perguntas de jurisprudência.
type Agente struct {
	consulta *Consulta
	modelo   ia.Modelo
}

// New devolve nil com o mcp-brasil desligado: o domínio some e a pergunta cai na conversa livre.
func New(c *Consulta, m ia.Modelo) *Agente {
	if c == nil {
		return nil
	}
	return &Agente{consulta: c, modelo: m}
}

// ResponderEquipe roda o laço com as ferramentas de jurisprudência.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		return a.consulta.executar(ctx, p, c)
	})
}

// doTribunal mais "stf", "stj" ou "tst" é a ferramenta dos acórdãos no mcp-brasil.
const doTribunal = "jurisprudencia_buscar_jurisprudencia_"

// noServidor dá o nome da ferramenta no mcp-brasil (as ferramentas da feature vêm com o prefixo "jurisprudencia_").
func noServidor(nome string, args map[string]any) (string, bool) {
	switch nome {
	case buscarJuris.Nome:
		t, _ := args["tribunal"].(string)
		delete(args, "tribunal")
		if t != "stf" && t != "stj" && t != "tst" {
			return "", false
		}
		return doTribunal + t, true
	case buscarSumulas.Nome, buscarRG.Nome, buscarInfo.Nome:
		return "jurisprudencia_" + nome, true
	}
	return "", false
}

// ParaADirecao diz onde a consulta registrada procurou e o quê, como saiu (spec 116, item 14); ferramenta é a do Caco e e, vazio na
// que não saiu.
func ParaADirecao(ferramenta string, e equipe.Envio) (onde, tema string) {
	onde = "acórdãos"
	switch ferramenta {
	case buscarSumulas.Nome:
		onde = "súmulas"
	case buscarRG.Nome:
		onde = "repercussão geral do STF"
	case buscarInfo.Nome:
		onde = "informativos"
	default:
		if _, t, ok := strings.Cut(e.Ferramenta, doTribunal); ok {
			onde += " do " + strings.ToUpper(t)
		}
	}
	var saiu []string
	if q, _ := e.Argumentos["query"].(string); q != "" {
		saiu = append(saiu, q)
	}
	if n, ok := e.Argumentos["tema"].(float64); ok { // a busca pelo número
		saiu = append(saiu, fmt.Sprintf("tema %.0f", n))
	}
	return onde, strings.Join(saiu, ", ")
}

// PedePrecedente diz se a pergunta pede como os tribunais decidem (gatilho do RAG híbrido).
var PedePrecedente = regexp.MustCompile(`(?i)\b(jurisprud[eê]ncia|precedente|julgado|ac[oó]rd[aã]o|s[uú]mula|repercuss[aã]o geral|tema \d+|informativo|entendimento d[oe]s? (stf|stj|tst|tribuna))`)

var reTribunal = regexp.MustCompile(`(?i)\b(stf|stj|tst)\b`)
