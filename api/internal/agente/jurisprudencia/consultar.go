package jurisprudencia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

// ErrTemaRecusado é a consulta que não saiu: o texto não ficou só com o tema.
var ErrTemaRecusado = errors.New("jurisprudencia: tema recusado")

// ErrVoltouVazia é o tribunal que respondeu sem nada (tribunal fora do ar volta como erro). Não prova que o julgado não
// existe: a busca exige todas as palavras e, no STJ, só lê o último mês publicado (mcp-brasil, jurisprudencia/client_stj.py).
var ErrVoltouVazia = errors.New("jurisprudencia: a busca voltou vazia")

const (
	naoConsultou = "Não consegui consultar a jurisprudência agora; diga isso à pessoa."
	soOTema      = "Não consultei: só o tema jurídico pode sair, em até 200 caracteres, sem nome, documento, número de processo nem " +
		"dado do caso. Pergunte de novo só com o tema; se não der, diga à pessoa que não consultou a jurisprudência."
	naoProva = "Nada com essas palavras, e isso não prova que não existe: todas precisam aparecer no julgado e, no STJ, a busca só lê o " +
		"último mês publicado. Tente uma vez com menos palavras. Se não vier, responda pelo que a pesquisa na internet trouxe, com o " +
		"link; sem ela, diga à pessoa que não achou nesta busca, e nunca que não há súmula ou julgado."
	maiorNumero = 9999 // o do tema tem até 4 dígitos: documento não passa por ele
)

// Limpar devolve só o tema público do texto; a conversa diz de quem se fala. ok falso ou erro é não consultar.
type Limpar func(ctx context.Context, tenant pgtype.UUID, texto, conversa string) (tema string, ok bool, err error)

// Consulta é a única saída para o servidor de jurisprudência: dela só sai o tema limpo (spec 113, item 1).
type Consulta struct {
	cli    *mcp.Cliente
	limpar Limpar
}

// NovaConsulta devolve nil com o servidor desligado.
func NovaConsulta(cli *mcp.Cliente, l Limpar) *Consulta {
	if cli == nil {
		return nil
	}
	return &Consulta{cli: cli, limpar: l}
}

// forma são as palavras que fazem a pergunta e não estão no julgado; o tribunal exige todas as que recebe.
var forma = regexp.MustCompile(`(?i)^(qual|quais|que|como|sobre|existe|existem|tem|têm|há|entende|entendem|busque|procure|pesquise|entendimentos?|posicionamento|` +
	`jurisprud[eê]ncias?|precedentes?|julgados?|ac[oó]rd[aã]os?|decide|decidem|decidiu|diz|dizem|stf|stj|tst|tribuna(l|is)|` +
	`de|do|da|dos|das|no|na|nos|nas|em|o|a|os|as|e|é|ao|para)$`)

// soOsTermos tira a forma da pergunta; expressão entre aspas, ou texto que é só forma, vai como veio.
func soOsTermos(tema string) string {
	if strings.Contains(tema, `"`) {
		return tema
	}
	var termos []string
	for _, p := range strings.Fields(tema) {
		if p = strings.Trim(p, ".,;:!?()"); p != "" && !forma.MatchString(p) {
			termos = append(termos, p)
		}
	}
	if len(termos) == 0 {
		return tema
	}
	return strings.Join(termos, " ")
}

// chamar limpa o tema, consulta e deixa no registro do pedido o que saiu, como saiu (spec 115, item 12a); nome é a ferramenta do Caco.
func (c *Consulta) chamar(ctx context.Context, tenant pgtype.UUID, nome, ferramenta string, args map[string]any, conversa string) (string, error) {
	if err := c.soOTema(ctx, tenant, args, conversa); err != nil {
		registrar(ctx, nome, nil, err)
		return "", err
	}
	saiu, err := json.Marshal(map[string]any{"ferramenta": ferramenta, "argumentos": args})
	if err != nil {
		return "", fmt.Errorf("registrar o que sai: %w", err)
	}
	texto, err := c.cli.Chamar(ctx, ferramenta, args)
	if err == nil && strings.HasPrefix(texto, "Nenhum") {
		texto, err = "", ErrVoltouVazia
	}
	registrar(ctx, nome, saiu, err)
	return texto, err
}

// soOTema troca, em args, o texto pelo tema limpo; com erro, nada pode sair.
func (c *Consulta) soOTema(ctx context.Context, tenant pgtype.UUID, args map[string]any, conversa string) error {
	q, _ := args["query"].(string)
	if strings.TrimSpace(q) == "" {
		delete(args, "query")
		return nil
	}
	tema, ok, err := c.limpar(ctx, tenant, q, conversa)
	if err != nil {
		return fmt.Errorf("limpar o tema: %w", err)
	}
	if !ok {
		return ErrTemaRecusado
	}
	args["query"] = soOsTermos(tema)
	return nil
}

// registrar grava a consulta com o que saiu; vazio é nada ter saído. Com erro na chamada, o tema pode já ter chegado ao tribunal, e
// por isso fica. A que a resposta de outra área encerrou não é erro (spec 115, item 12).
func registrar(ctx context.Context, nome string, saiu json.RawMessage, err error) {
	r := equipe.Registro{Ferramenta: nome, Resultado: equipe.ResultadoOk, Parametros: saiu}
	encerrada := errors.Is(context.Cause(ctx), context.Canceled)
	switch {
	case err == nil:
		r.Itens = 1
	case errors.Is(err, ErrTemaRecusado):
		r.Resultado = equipe.ResultadoRecusada
	case encerrada && len(saiu) == 0:
		return
	case !encerrada:
		r.Resultado = equipe.ResultadoErro
	}
	equipe.Anotar(ctx, r)
}

// executar atende a ferramenta do modelo; campo fora do esquema não sai.
func (c *Consulta) executar(ctx context.Context, p equipe.Pedido, ch ia.Chamada) ia.Resultado {
	var args map[string]any
	if json.Unmarshal(ch.Entrada, &args) != nil || args == nil {
		return equipe.Recusar(ctx, ch.Nome, p.Quem.TenantID, "Entrada inválida.")
	}
	nome, ok := noServidor(ch.Nome, args)
	if !ok {
		return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
	}
	maps.DeleteFunc(args, foraDoEsquema)
	var conversa strings.Builder
	for _, m := range p.Mensagens {
		conversa.WriteString(m.Texto + "\n")
	}
	texto, err := c.chamar(ctx, p.Quem.TenantID, ch.Nome, nome, args, conversa.String())
	frase := naoConsultou
	switch {
	case errors.Is(err, ErrTemaRecusado):
		frase = soOTema
	case errors.Is(err, ErrVoltouVazia):
		frase = naoProva
	}
	r := equipe.Devolver(equipe.ComRegistro(ctx, nil), ch.Nome, p.Quem.TenantID, texto, err, frase) // chamar já registrou
	return equipe.Delimitar(ctx, ch.Nome, p.Quem.TenantID, "jurisprudência dos tribunais", r)
}

func foraDoEsquema(campo string, v any) bool {
	switch campo {
	case "query":
		return false
	case "tribunal":
		return v != "stf" && v != "stj" && v != "tst"
	case "tema", "pagina", "tamanho":
		n, numero := v.(float64)
		return !numero || n > maiorNumero
	}
	return true
}

// Trechos busca julgados do tribunal citado (STJ quando nenhum) para a pergunta; nada se ela não pede precedente. Com
// ErrTemaRecusado, nada saiu.
func (c *Consulta) Trechos(ctx context.Context, tenant pgtype.UUID, pergunta, conversa string) ([]string, error) {
	if c == nil || !PedePrecedente.MatchString(pergunta) {
		return nil, nil
	}
	t := strings.ToLower(reTribunal.FindString(pergunta))
	if t == "" {
		t = "stj"
	}
	texto, err := c.chamar(ctx, tenant, buscarJuris.Nome, "jurisprudencia_buscar_jurisprudencia_"+t, map[string]any{"query": pergunta, "tamanho": 5}, conversa)
	if err != nil || strings.TrimSpace(texto) == "" {
		return nil, err
	}
	return []string{texto}, nil
}
