package agente

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Códigos dos vetos, na ordem em que são conferidos (spec 018, cenário 19).
const (
	VetoAtendimento    = "atendimento"
	VetoJanela         = "janela"
	VetoPromessa       = "promessa_juridica"
	VetoTermoInterno   = "termo_interno"
	VetoRepeticao      = "repeticao"
	VetoNegaAutomatico = "nega_automatico"
)

const atendimentoIA = "ia"

// Rascunho é a mensagem que o agente quer enviar, com o estado da conversa que os vetos conferem.
type Rascunho struct {
	Texto         string
	Atendimento   string
	Bloqueado     bool
	JanelaAberta  bool
	DoCliente     []string // mensagens da rajada: o classificador vê se perguntaram se é robô
	UltimasSaidas []string // últimas 20 saídas da conversa, para a repetição
	Material      []string // trechos do material consultados no turno: valor que está neles não é promessa (spec 027)
	TemRetorno    bool     // há retorno agendado na conversa ou neste turno (spec 028, cenário 4)
	TemConsulta   bool     // há consulta à equipe aberta na conversa (spec 021, cenário 4)
	// ConsultaEsperandoEquipe libera o "te retorno" sem prazo: a volta vem com a resposta da equipe (spec 021, cenário 2).
	ConsultaEsperandoEquipe bool
}

// Veto é o motivo de o rascunho não sair; ParaOModelo volta ao modelo como correção.
type Veto struct {
	Codigo      string
	ParaOModelo string
}

// Vetos confere o rascunho antes do envio; promessa jurídica e negar ser automático vêm de um modelo rápido.
type Vetos struct {
	modelo ia.Modelo
}

// NewVetos cria os vetos com o modelo do classificador.
func NewVetos(m ia.Modelo) *Vetos {
	return &Vetos{modelo: m}
}

// Conferir devolve o primeiro veto na ordem do cenário 19, ou nil se o rascunho pode sair.
func (v *Vetos) Conferir(ctx context.Context, r Rascunho) (*Veto, ia.Uso, error) {
	if r.Bloqueado || r.Atendimento != atendimentoIA {
		return &Veto{VetoAtendimento, "A conversa não está mais com o atendimento automático. Não envie nada e encerre."}, ia.Uso{}, nil
	}
	if !r.JanelaAberta {
		return &Veto{VetoJanela, "A janela de 24 horas do WhatsApp está fechada: mensagem livre não sai. Encerre."}, ia.Uso{}, nil
	}
	if veto := promessaSemRetorno(r); veto != nil {
		return veto, ia.Uso{}, nil
	}
	if veto := promessaSemConsulta(r); veto != nil {
		return veto, ia.Uso{}, nil
	}
	c, uso, err := v.classificar(ctx, r)
	if err != nil {
		return nil, uso, err
	}
	if c.PromessaJuridica {
		return &Veto{VetoPromessa, "A resposta promete resultado, prazo de processo ou honorário fora da tabela. " +
			"Reescreva sem prometer, ou passe ao humano."}, uso, nil
	}
	if termo := termoInterno(r.Texto); termo != "" {
		return &Veto{VetoTermoInterno, fmt.Sprintf("A resposta usa o termo interno %q. Reescreva com as palavras do cliente.", termo)}, uso, nil
	}
	if repetida(r.Texto, r.UltimasSaidas) {
		return &Veto{VetoRepeticao, "A resposta é quase igual a mensagens já enviadas. Diga algo novo, ou passe ao humano."}, uso, nil
	}
	if c.NegaSerAutomatico {
		return &Veto{VetoNegaAutomatico, "Nunca diga que é uma pessoa: o atendimento é automático. Reescreva sem negar isso."}, uso, nil
	}
	return nil, uso, nil
}
