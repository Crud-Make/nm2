// Package ensino é o agente da equipe que ensina o atendimento (spec 064): o admin conversa e o que ele ensina vira
// ajuste no manual do Dr. Carlos (identidade do escritório, spec 062). Publicar é nível 4: acima do teto do escritório
// vira cartão (spec 092).
package ensino

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// TipoAjustar é a ação de publicar o manual ajustado.
const TipoAjustar = "ensino.ajustar_manual"

const prompt = `Você é quem cuida do manual do atendimento do escritório (o Dr. Carlos, que responde os clientes).
O manual é a memória do Dr. Carlos. A pessoa vai ensinar, corrigir, acrescentar algo no jeito de atender ou contar
um fato (da vida dele, do escritório, do sistema) que ele deva saber ao atender. Use propor_ajuste_do_manual uma vez: troque o trecho
exato do manual que precisa mudar e/ou acrescente o texto novo, no mesmo estilo do manual. O resultado diz se o
ajuste já foi guardado ou se virou cartão: no cartão o manual ainda não mudou, só muda quando a pessoa confirmar. Diga em
uma frase qual dos dois foi e o que muda. Não invente regra, preço ou prazo que a pessoa não disse. Se ela só perguntar o
que o manual diz, responda pelo manual, sem propor.
Se o que ela conta é procedimento, regra ou decisão interna que o Caco (o assistente da equipe) deve saber responder, e não o
jeito de atender o cliente, use propor_conhecimento, com as palavras dela: vira um cartão que ela confirma e, se
ela não é da direção, a direção ainda aprova. Se em vez do cartão voltar uma regra que já vale, chame de novo dizendo qual sai.
Não diga que já guardou. Informação de um cliente, processo ou tarefa não entra.
` + equipe.Regras

// Manual é a identidade do escritório (agente.Modulo): ler a publicada e publicar versão nova.
type Manual interface {
	VerIdentidade(ctx context.Context, tenant pgtype.UUID) (agente.Identidade, error)
	SalvarIdentidade(ctx context.Context, tenant, usuario pgtype.UUID, texto string) (agente.Identidade, error)
}

// Agente propõe e publica o ajuste do manual.
type Agente struct {
	manual Manual
	modelo ia.Modelo
	base   Base
}

// New recebe o manual (agente.Modulo) e o modelo da plataforma.
func New(m Manual, mo ia.Modelo) *Agente { return &Agente{manual: m, modelo: mo} }

// ComBase liga o que se ensina ao Caco (spec 112); sem ela, só o manual.
func (a *Agente) ComBase(b Base) *Agente {
	a.base = b
	return a
}

// pedir oferece o ensinamento com a base ligada e a memória quando o pedido a traz: o pedido de lembrar que chegou aqui por
// engano também é atendido (spec 115, item 2).
func (a *Agente) pedir(ctx context.Context, p equipe.Pedido) ia.Pedido {
	instrucoes, ferramentas := prompt, []ia.Ferramenta{ProporAjuste}
	if a.base != nil {
		ferramentas = append(ferramentas, ProporConhecimento)
	}
	if p.OfereceLembrar(ctx) {
		instrucoes, ferramentas = instrucoes+equipe.InstrucoesDeLembrar, append(ferramentas, equipe.Lembrar)
	}
	return equipe.Pedir(instrucoes, ferramentas, p)
}

// ResponderEquipe propõe o ajuste do manual, que só admin faz (spec 064, item 3), ou o ensinamento do Caco, de qualquer um.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	var ajustou bool
	var cartao *equipe.Acao
	if pt := equipe.DoPortao(ctx); pt != nil {
		pt.Conferir = func(ctx context.Context, c ia.Chamada) (ia.Resultado, bool) { return a.conferirAjuste(ctx, p.Quem, c) }
	}
	ped := a.pedir(ctx, p)
	ped.MaxTokens = 4096
	r, err := equipe.Rodar(ctx, a.modelo, ped, func(ctx context.Context, c ia.Chamada) ia.Resultado {
		t := p.Quem.TenantID
		switch {
		case c.Nome == equipe.Lembrar.Nome && p.Lembrar != nil:
			cartao = nil // se a memória não gravar, ele continua no portão
			return p.Lembrar(ctx, c)
		case c.Nome == ProporConhecimento.Nome && a.base != nil && cartao == nil && !equipe.JaPropos(ctx):
			ac, res := ProporAprendizado(ctx, a.base, p.Quem, c)
			if cartao = ac; ac != nil {
				equipe.Propor(ctx, ac)
			}
			return res
		case c.Nome != ProporAjuste.Nome && c.Nome != ProporConhecimento.Nome:
			return equipe.Recusar(ctx, equipe.Desconhecida, t, "Ferramenta desconhecida.")
		case ajustou || c.Nome == ProporConhecimento.Nome:
			return equipe.Recusar(ctx, c.Nome, t, "Já propus um ajuste nesta resposta; responda à pessoa.")
		}
		ac, frase := a.propor(ctx, p.Quem, c.Entrada)
		if ac == nil {
			return equipe.Recusar(ctx, c.Nome, t, frase)
		}
		// só chega aqui com o cartão aceito ou com o teto do escritório no nível 4
		msg, err := a.ExecutarAcao(ctx, p.Quem, *ac)
		if err != nil {
			return equipe.Recusar(ctx, c.Nome, t, "Não consegui guardar agora; diga isso.")
		}
		ajustou = true
		return equipe.Devolver(ctx, c.Nome, t, map[string]any{"guardado": true, "mensagem": msg}, nil, "")
	})
	r.Acao = cartao
	return r, err
}

// dados é o que a ação guarda: o texto novo inteiro e a versão de onde ele saiu.
type dados struct {
	Texto      string `json:"texto"`
	VersaoBase int32  `json:"versaoBase"`
}

func paraJSON(d dados) json.RawMessage {
	b, _ := json.Marshal(d) // struct de string e int: não falha
	return b
}
