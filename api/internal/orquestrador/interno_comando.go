package orquestrador

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// comandos valem como o botão do cartão aberto (spec 063, item 3): true aceita, false recusa.
var comandos = map[string]bool{"confirma": true, "confirmar": true, "confirmo": true, "cancela": false, "cancelar": false}

// Textos fixos da decisão pela fala; nenhum chama modelo.
const (
	textoConfirmou  = "Pronto, criei a tarefa."
	textoCancelou   = "Cancelei a proposta."
	textoFaltaDado  = "Falta dado para criar a tarefa. Complete no cartão."
	textoJaDecidida = "Essa proposta já foi decidida ou expirou."
	// tituloSemPermissao vale para o 403 do aceite e para a fala: sem nome de papel nem de ferramenta.
	tituloSemPermissao = "Você não tem permissão para fazer isso."
)

var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")

// normalizar deixa minúsculas, sem acento, sem pontuação e sem espaços nas pontas.
func normalizar(s string) string {
	s = semAcento.Replace(strings.ToLower(s))
	s = strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

// comando decide a proposta aberta da conversa quando a pergunta é só "confirma" ou "cancela", pelo mesmo caminho do
// botão, com o papel de quem falou conferido de novo. Outra frase, ou sem proposta aberta, devolve false: pergunta normal.
func (n *Interno) comando(ctx context.Context, p db.PedidosAgenteInterno) (saida, bool) {
	falas, err := chat.Historico(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID, 1)
	if err != nil {
		return saida{}, false
	}
	aceitar, ok := comandos[normalizar(falas[len(falas)-1].Texto)]
	if !ok {
		return saida{}, false
	}
	prop, err := db.New(n.pool).PropostaAbertaDaConversa(ctx, db.PropostaAbertaDaConversaParams{TenantID: p.TenantID,
		ConversaID: p.ConversaID, UsuarioID: p.UsuarioID})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			logFalha(ctx, p, "proposta aberta", err)
		}
		return saida{}, false
	}
	var a Aceite
	quem, err := n.pessoas.Identidade(ctx, p.TenantID, p.UsuarioID)
	if err == nil && aceitar {
		a, err = NovosCartoes(n.pool, n.agentes, n.pessoas).AceitarProposta(ctx, quem, prop.ID, Complemento{})
	} else if err == nil {
		_, err = NovosCartoes(n.pool, n.agentes, n.pessoas).RecusarProposta(ctx, quem, prop.ID)
	}
	return saidaDoComando(ctx, p, aceitar, a.Texto, err), true
}

// saidaDoComando responde o resultado da decisão; a ação executada responde o texto do dono, recusa por regra ou
// permissão vira o motivo, erro inesperado vira falhou.
func saidaDoComando(ctx context.Context, p db.PedidosAgenteInterno, aceitar bool, texto string, err error) saida {
	regra, ehRegra := errors.AsType[*tarefa.ErrRegraClickNM](err)
	nf, naoFez := errors.AsType[*naoFeita](err)
	switch {
	case err == nil && aceitar && texto != "":
		return saida{resultado: resultadoRespondeu, texto: texto}
	case err == nil && aceitar:
		return saida{resultado: resultadoCriou, texto: textoConfirmou}
	case err == nil:
		return saida{resultado: resultadoRespondeu, texto: textoCancelou}
	case errors.Is(err, ErrFaltaDado):
		return saida{resultado: resultadoRespondeu, texto: textoFaltaDado}
	case errors.Is(err, ErrPropostaFechada):
		return saida{resultado: resultadoRespondeu, texto: textoJaDecidida}
	case errors.Is(err, ErrCacoSuspenso):
		return saida{resultado: resultadoRespondeu, texto: agente.TextoCacoSuspenso}
	case negada(err):
		return saida{resultado: resultadoRespondeu, texto: tituloSemPermissao}
	case ehRegra:
		return saida{resultado: resultadoRespondeu, texto: regra.Titulo}
	case naoFez:
		return saida{resultado: resultadoRespondeu, texto: nf.motivo}
	}
	logFalha(ctx, p, "decidir pela fala", err)
	return saida{resultado: resultadoFalhou, texto: textoFalhou}
}
