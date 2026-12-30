// Package leis é o agente de legislação do Caco (spec 080): busca a norma, lê o artigo e procura no texto oficial
// pelo leis-mcp, sempre citando a fonte e avisando da vigência. Também dá os trechos de lei ao RAG do acervo.
package leis

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

// AvisoVigencia vai em toda resposta com lei (guardrail, não só prompt).
const AvisoVigencia = "Aviso: confira a vigência e a redação atual na fonte oficial antes de usar."

// Fonte é o rótulo dos trechos de lei juntados ao contexto do acervo.
const Fonte = "Legislação (fonte oficial)"

const prompt = `Você é o agente de legislação do escritório. Responde pelo texto oficial das normas brasileiras.
Sempre use as ferramentas antes de responder: buscar_lei para achar a norma, ler_artigo para o texto exato do
dispositivo e buscar_no_texto_da_lei para achar onde a lei fala de um assunto.
Cite sempre a fonte: o link oficial (normas.leg.br) que a ferramenta devolveu, e a situação de vigência e redação.
Transcreva o texto exato do dispositivo; separe o que a lei diz da sua interpretação. Se a ferramenta não achou,
diga que não encontrou a norma ou o artigo; nunca cite lei de memória.
` + equipe.Regras

var (
	buscarLei = ia.Ferramenta{Nivel: 1, Nome: "buscar_lei", Descricao: "Acha a norma (lei, código, decreto) e devolve título, ementa, vigência e a fonte oficial; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"referencia":{"type":"string","maxLength":200,"description":"ex.: \"Lei 8.245/91\", \"CLT\", \"CPC\", \"LC 123/2006\""},
		"numero":{"type":"string","maxLength":20},"ano":{"type":"integer"},"limite":{"type":"integer","minimum":1,"maximum":10}}}`)}
	lerArtigo = ia.Ferramenta{Nivel: 1, Nome: "ler_artigo", Descricao: "Texto exato de um artigo (e parágrafo, inciso, alínea) de uma norma, com vigência e fonte; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["norma","artigo"],"properties":{
		"norma":{"type":"string","maxLength":200},"artigo":{"type":"string","maxLength":20},
		"paragrafo":{"type":"string","maxLength":20},"inciso":{"type":"string","maxLength":20},"alinea":{"type":"string","maxLength":5}}}`)}
	buscarNoTexto = ia.Ferramenta{Nivel: 1, Nome: "buscar_no_texto_da_lei", Descricao: "Procura uma palavra ou trecho no texto de uma norma (ou nas já baixadas) e diz o artigo de cada ocorrência; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["consulta"],"properties":{
		"consulta":{"type":"string","minLength":1,"maxLength":300},"norma":{"type":"string","maxLength":200},"limite":{"type":"integer","minimum":1,"maximum":20}}}`)}
	// nome da ferramenta do Caco -> nome no leis-mcp
	noServidor = map[string]string{buscarLei.Nome: "buscar_norma", lerArtigo.Nome: "ler_artigo", buscarNoTexto.Nome: "buscar_texto"}
)

// Ferramentas são as ferramentas de lei do Caco.
var Ferramentas = []ia.Ferramenta{buscarLei, lerArtigo, buscarNoTexto}

// Agente responde perguntas de legislação.
type Agente struct {
	cli    *mcp.Cliente
	modelo ia.Modelo
	tarjar Tarjar
}

// New devolve nil com o leis-mcp desligado: o domínio some e a pergunta cai na conversa livre.
func New(cli *mcp.Cliente, m ia.Modelo) *Agente {
	if cli == nil {
		return nil
	}
	return &Agente{cli: cli, modelo: m}
}

// ResponderEquipe roda o laço com as ferramentas de lei e garante o aviso de vigência.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	r, err := equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		return a.executar(ctx, p, c)
	})
	if err == nil && !strings.Contains(strings.ToLower(r.Texto), "vigência") {
		r.Texto = strings.TrimSpace(r.Texto) + "\n\n" + AvisoVigencia
	}
	return r, err
}

// executar repassa a chamada ao leis-mcp com os mesmos argumentos (os nomes são os do servidor); norma que ele não
// entendeu é tentada mais uma vez, e o motivo da recusa chega ao modelo para ele se corrigir.
func (a *Agente) executar(ctx context.Context, p equipe.Pedido, c ia.Chamada) ia.Resultado {
	nome, ok := noServidor[c.Nome]
	if !ok {
		return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
	}
	var args map[string]any
	if json.Unmarshal(c.Entrada, &args) != nil {
		return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Entrada inválida.")
	}
	texto, err := Consultar(ctx, a.cli, a.tarjar, p.Quem.TenantID, Chamada{c.Nome, nome, args})
	frase := "Não consegui consultar a legislação agora; diga isso à pessoa."
	var recusa mcp.Recusa
	if errors.As(err, &recusa) {
		motivo, _ := ia.Conteudo("legislação oficial", recusa.Motivo)
		frase = "A base de legislação respondeu, mas recusou o pedido: " + motivo +
			" Corrija a chamada por esse motivo; se não der, diga à pessoa o que não foi achado."
	}
	r := equipe.Devolver(equipe.ComRegistro(ctx, nil), c.Nome, p.Quem.TenantID, texto, err, frase) // Consultar já registrou
	return equipe.Delimitar(ctx, c.Nome, p.Quem.TenantID, "legislação oficial", r)
}

// corrigirNorma troca, em args, a norma que o servidor não entendeu ("CPC (Lei nº 13.105/2015)") pela que está dentro
// dela. O número com ano vem antes do nome, que pode ser só o começo de outro: "Código Civil de 1916 (Lei 3.071/1916)".
func corrigirNorma(args map[string]any, err error) bool {
	var recusa mcp.Recusa
	if !errors.As(err, &recusa) || !reNormaRecusada.MatchString(recusa.Motivo) {
		return false
	}
	for _, campo := range []string{"referencia", "norma"} {
		enviada, _ := args[campo].(string)
		if norma := cmp.Or(reNormaComAno.FindString(enviada), reNorma.FindString(enviada)); norma != "" && norma != strings.TrimSpace(enviada) {
			args[campo] = norma
			return true
		}
	}
	return false
}

const (
	especieDaNorma = `(?:lei complementar|lei|lc|decreto(?:[- ]lei)?|dl)\s*(?:n[º°.]*\s*)?`
	normaNumerada  = especieDaNorma + `[\d.]+`
	normaPeloNome  = `(?:clt|cpc|cpp|cdc|ctn|eca|cc)\b|c[oó]digo (?:de processo )?(?:civil|penal(?: militar)?)|constitui[cç][aã]o`
)

var (
	// CitaLei diz se a pergunta fala de lei, artigo, código ou súmula (gatilho do RAG híbrido).
	CitaLei = regexp.MustCompile(`(?i)\b(art\.|artigo|lei\b|leis\b|clt|cpc|cpp|cdc|ctn|eca|c[oó]digo|s[uú]mula|constitui[cç][aã]o|decreto|cf/88|inciso|par[aá]grafo)`)
	reNorma = regexp.MustCompile(`(?i)\b(?:` + normaPeloNome + `|` + normaNumerada + `(?:/\d{2,4})?)`)
	reArt   = regexp.MustCompile(`(?i)\bart(?:igo|\.)?\s*(\d+(?:-[a-z])?)`)

	reNormaComAno = regexp.MustCompile(`(?i)\b` + normaNumerada + `/\d{2,4}`)
	// reNormaRecusada são as recusas do leis-mcp à norma em si (messages.py: UNKNOWN_REFERENCE e NORM_NOT_FOUND).
	reNormaRecusada = regexp.MustCompile(`Não entendi a referência|Nenhuma norma encontrada para`)
)

// Trechos busca no leis-mcp o que a pergunta cita: o artigo da norma, ou a norma; nada se não reconhece a norma. A consulta
// fica registrada como a da ferramenta.
func Trechos(ctx context.Context, cli *mcp.Cliente, pergunta string) ([]string, error) {
	if cli == nil || !CitaLei.MatchString(pergunta) {
		return nil, nil
	}
	norma := reNorma.FindString(pergunta)
	if norma == "" {
		return nil, nil
	}
	nome, args := buscarLei.Nome, map[string]any{"referencia": norma, "limite": 3}
	if m := reArt.FindStringSubmatch(pergunta); m != nil {
		nome, args = lerArtigo.Nome, map[string]any{"norma": norma, "artigo": m[1]}
	}
	texto, err := Consultar(ctx, cli, nil, pgtype.UUID{}, Chamada{nome, noServidor[nome], args}) // só a norma e o artigo: nada a tarjar
	if err != nil || strings.TrimSpace(texto) == "" {
		return nil, err
	}
	return []string{texto + "\n" + AvisoVigencia}, nil
}
