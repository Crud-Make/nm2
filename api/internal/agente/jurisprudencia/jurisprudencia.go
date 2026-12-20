// Package jurisprudencia é o agente de jurisprudência do Caco (spec 082): busca julgados do STF, STJ e TST, súmulas,
// temas de repercussão geral e informativos pela feature jurisprudencia do mcp-brasil, sempre citando a fonte.
package jurisprudencia

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

// Fonte é o rótulo dos trechos de jurisprudência juntados ao contexto do acervo.
const Fonte = "Jurisprudência (STF, STJ, TST)"

const prompt = `Você é o agente de jurisprudência do escritório. Responde pelo que os tribunais superiores decidiram.
Sempre use as ferramentas antes de responder: buscar_jurisprudencia no tribunal certo (stf, stj ou tst; trabalhista é tst),
buscar_sumulas, buscar_repercussao_geral (pelo número do tema ou texto) e buscar_informativos.
Cite sempre o tribunal, o número do processo ou da súmula/tema, a data e o link que a ferramenta devolveu.
Separe o que o tribunal decidiu da sua interpretação. Se a ferramenta não achou, diga que não encontrou;
nunca cite julgado ou súmula de memória.
` + equipe.Regras

const consulta = `"query":{"type":"string","minLength":1,"maxLength":300,"description":"termos de busca"}`

var (
	buscarJuris = ia.Ferramenta{Nivel: 1, Nome: "buscar_jurisprudencia", Descricao: "Busca acórdãos e decisões no STF, STJ ou TST (ementa, processo, data e link); só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["tribunal","query"],"properties":{
		"tribunal":{"type":"string","enum":["stf","stj","tst"]},` + consulta + `,"pagina":{"type":"integer","minimum":1},"tamanho":{"type":"integer","minimum":1,"maximum":20}}}`)}
	buscarSumulas = ia.Ferramenta{Nivel: 1, Nome: "buscar_sumulas", Descricao: "Súmulas (e vinculantes) do STF, com filtro por texto; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"tribunal":{"type":"string","enum":["stf"]},"query":{"type":"string","maxLength":300}}}`)}
	buscarRG = ia.Ferramenta{Nivel: 1, Nome: "buscar_repercussao_geral", Descricao: "Temas de repercussão geral do STF por número do tema ou texto; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"query":{"type":"string","maxLength":300},"tema":{"type":"integer","minimum":1}}}`)}
	buscarInfo = ia.Ferramenta{Nivel: 1, Nome: "buscar_informativos", Descricao: "Informativos de jurisprudência do STF, STJ ou TST; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"tribunal":{"type":"string","enum":["stf","stj","tst"]},"query":{"type":"string","maxLength":300}}}`)}
)

// Ferramentas são as ferramentas de jurisprudência do Caco.
var Ferramentas = []ia.Ferramenta{buscarJuris, buscarSumulas, buscarRG, buscarInfo}

// Agente responde perguntas de jurisprudência.
type Agente struct {
	cli    *mcp.Cliente
	modelo ia.Modelo
}

// New devolve nil com o mcp-brasil desligado: o domínio some e a pergunta cai na conversa livre.
func New(cli *mcp.Cliente, m ia.Modelo) *Agente {
	if cli == nil {
		return nil
	}
	return &Agente{cli: cli, modelo: m}
}

// ResponderEquipe roda o laço com as ferramentas de jurisprudência.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		return Executar(ctx, a.cli, p, c)
	})
}

// noServidor dá o nome da ferramenta no mcp-brasil (as ferramentas da feature vêm com o prefixo "jurisprudencia_").
func noServidor(nome string, args map[string]any) (string, bool) {
	switch nome {
	case buscarJuris.Nome:
		t, _ := args["tribunal"].(string)
		delete(args, "tribunal")
		if t != "stf" && t != "stj" && t != "tst" {
			return "", false
		}
		return "jurisprudencia_buscar_jurisprudencia_" + t, true
	case buscarSumulas.Nome, buscarRG.Nome, buscarInfo.Nome:
		return "jurisprudencia_" + nome, true
	}
	return "", false
}

// Executar repassa a chamada ao mcp-brasil.
func Executar(ctx context.Context, cli *mcp.Cliente, p equipe.Pedido, c ia.Chamada) ia.Resultado {
	var args map[string]any
	if json.Unmarshal(c.Entrada, &args) != nil || args == nil {
		return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Entrada inválida.")
	}
	nome, ok := noServidor(c.Nome, args)
	if !ok {
		return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
	}
	texto, err := cli.Chamar(ctx, nome, args)
	return equipe.Devolver(ctx, c.Nome, p.Quem.TenantID, texto, err, "Não consegui consultar a jurisprudência agora; diga isso à pessoa.")
}

// PedePrecedente diz se a pergunta pede como os tribunais decidem (gatilho do RAG híbrido).
var PedePrecedente = regexp.MustCompile(`(?i)\b(jurisprud[eê]ncia|precedente|julgado|ac[oó]rd[aã]o|s[uú]mula|repercuss[aã]o geral|tema \d+|informativo|entendimento d[oe]s? (stf|stj|tst|tribuna))`)

var reTribunal = regexp.MustCompile(`(?i)\b(stf|stj|tst)\b`)

// Trechos busca julgados do tribunal citado (STJ quando nenhum) para a pergunta; nada se ela não pede precedente.
func Trechos(ctx context.Context, cli *mcp.Cliente, pergunta string) ([]string, error) {
	if cli == nil || !PedePrecedente.MatchString(pergunta) {
		return nil, nil
	}
	t := strings.ToLower(reTribunal.FindString(pergunta))
	if t == "" {
		t = "stj"
	}
	texto, err := cli.Chamar(ctx, "jurisprudencia_buscar_jurisprudencia_"+t, map[string]any{"query": pergunta, "tamanho": 5})
	if err != nil || strings.TrimSpace(texto) == "" {
		return nil, err
	}
	return []string{texto}, nil
}
