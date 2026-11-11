package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// O chat do documento (spec 056, item 22) é a conversa da 056-A2 numa minuta ou análise pronta: a IA lê a versão atual
// com os parágrafos numerados e devolve, em JSON, a resposta e as alterações que propõe; quem aceita é o advogado.

const (
	// maxPedidoDocumento é o teto do documento mais a mensagem no chat do documento; acima, 422.
	maxPedidoDocumento = 50_000
	maxTrechoAlteracao = 20_000
	// maxTokensDocumento: a resposta traz os trechos novos, então sai maior que a do chat.
	maxTokensDocumento = 8000
)

// ErrPedidoGrande é o documento mais a mensagem acima de 50 mil caracteres: vira 422.
var ErrPedidoGrande = errors.New("minutas: documento e mensagem grandes demais")

const instrucoesDocumento = `Agora você também edita o documento abaixo, a pedido do advogado. Os parágrafos vêm numerados
([1], [2]...). Responda SÓ com um objeto JSON, sem texto fora dele, no formato:
{"resposta": "o que você responde ao advogado", "alteracoes": [{"paragrafo": 3, "antes": "trecho exato", "depois": "trecho novo"}]}
- "antes" é copiado letra por letra do parágrafo indicado; vazio = inserir no fim do parágrafo. "depois" vazio = remover.
- Proponha só o que o advogado pediu; sem pedido de mudança, "alteracoes" vem vazia.`

// alteracaoProposta é a alteração que a IA propôs e passou na validação, já sem a tarja.
type alteracaoProposta struct {
	Paragrafo int    `json:"paragrafo"`
	Antes     string `json:"antes"`
	Depois    string `json:"depois"`
}

type respostaDocumento struct {
	Resposta   string              `json:"resposta"`
	Alteracoes []alteracaoProposta `json:"alteracoes"`
}

// lerVersaoAtual decodifica a versão atual da minuta.
func lerVersaoAtual(ctx context.Context, q *db.Queries, mi db.Minuta) (*No, error) {
	v, err := q.AcharVersao(ctx, db.AcharVersaoParams{TenantID: mi.TenantID, MinutaID: mi.ID, Numero: mi.VersaoAtual})
	if err != nil {
		return nil, fmt.Errorf("achar versão atual: %w", err)
	}
	var doc No
	if err := json.Unmarshal(v.Conteudo, &doc); err != nil {
		return nil, fmt.Errorf("ler versão atual: %w", err)
	}
	return &doc, nil
}

// conferirChatDocumento: só em pronta com versão; o documento e a mensagem juntos até 50 mil caracteres.
func (m *Modulo) conferirChatDocumento(ctx context.Context, mi db.Minuta, texto string) error {
	if mi.Estado != EstadoPronta || mi.VersaoAtual < 1 {
		return ErrEstado
	}
	doc, err := lerVersaoAtual(ctx, db.New(m.pool), mi)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(paragrafosNumerados(doc))+utf8.RuneCountInString(texto) > maxPedidoDocumento {
		return ErrPedidoGrande
	}
	return nil
}

// juntarDocumento põe no pedido do chat o documento tarjado e a regra do JSON; devolve o documento lido.
func (m *Modulo) juntarDocumento(ctx context.Context, mi db.Minuta, c contextoGeracao, p *ia.Pedido) (*No, error) {
	doc, err := lerVersaoAtual(ctx, db.New(m.pool), mi)
	if err != nil {
		return nil, err
	}
	tarjado, err := c.anon.tarjarGuardado(paragrafosNumerados(doc), "o documento")
	if err != nil {
		return nil, motivoFalha(err.Error())
	}
	p.Estavel += "\n\n" + instrucoesDocumento + "\n\n## Documento (versão atual)\n" + tarjado
	p.MaxTokens = maxTokensDocumento
	return doc, nil
}

// lerRespostaDocumento tira a resposta e as alterações do JSON da IA, desfaz a tarja e descarta a alteração cujo
// trecho não está no parágrafo; a resposta diz quantas foram descartadas. Sem JSON, o texto inteiro é a resposta.
func lerRespostaDocumento(anon *anonimizador, doc *No, texto string) (string, []alteracaoProposta) {
	var r respostaDocumento
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini || json.Unmarshal([]byte(texto[ini:fim+1]), &r) != nil {
		return anon.devolver(texto), nil
	}
	blocos := blocosDeTexto(doc)
	var validas []alteracaoProposta
	for _, a := range r.Alteracoes {
		a.Antes, a.Depois = anon.devolver(a.Antes), anon.devolver(a.Depois)
		if alteracaoValida(blocos, a) {
			validas = append(validas, a)
		}
	}
	resposta := anon.devolver(r.Resposta)
	if n := len(r.Alteracoes) - len(validas); n > 0 {
		resposta += fmt.Sprintf("\n\n(Não achei no documento o trecho de %d alteração(ões); ela(s) ficou(aram) de fora.)", n)
	}
	return resposta, validas
}

func alteracaoValida(blocos []*No, a alteracaoProposta) bool {
	if a.Paragrafo < 1 || a.Paragrafo > len(blocos) || a.Antes == a.Depois {
		return false
	}
	if utf8.RuneCountInString(a.Antes) > maxTrechoAlteracao || utf8.RuneCountInString(a.Depois) > maxTrechoAlteracao {
		return false
	}
	return strings.Contains(textoDoBloco(*blocos[a.Paragrafo-1]), a.Antes)
}
