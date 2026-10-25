package agente

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// motivosDoVeto são os motivos da passagem quando o mesmo veto barra 3 vezes (cenário 20).
var motivosDoVeto = map[string]string{
	VetoJanela:         "A janela de 24 h do WhatsApp fechou",
	VetoPromessa:       "O assunto pede promessa que só o advogado pode fazer",
	VetoTermoInterno:   "A resposta automática foi barrada três vezes",
	VetoRepeticao:      "O atendimento automático estava se repetindo",
	VetoNegaAutomatico: "O cliente perguntou se fala com uma pessoa",
}

// responder passa o texto pelos vetos e envia com a chave <turno>:<n> (cenários 10, 11 e 19).
func (t *Turno) responder(ctx context.Context, e *execucao, texto string) (ia.Resultado, error) {
	if e.enviadas >= maxEnvios {
		return recusa("Já foram 3 mensagens neste turno; espere o cliente responder."), nil
	}
	if e.enviadas == 0 {
		if err := t.conferirVelha(ctx, e); err != nil {
			return ia.Resultado{}, err
		}
	}
	veto, uso, err := t.vetos.Conferir(ctx, Rascunho{
		Texto: texto, Atendimento: e.c.Atendimento, Bloqueado: e.c.Bloqueado, JanelaAberta: e.c.JanelaAberta,
		DoCliente: e.rajada, UltimasSaidas: e.saidas,
	})
	e.somar(uso)
	if err != nil {
		return ia.Resultado{}, fmt.Errorf("vetos: %w", err)
	}
	if veto != nil {
		return t.vetar(ctx, e, veto)
	}
	return t.enviar(ctx, e, texto)
}

// conferirVelha: antes do 1º envio, mensagem nova do cliente recomeça o turno; passados 120 s, responde mesmo assim.
func (t *Turno) conferirVelha(ctx context.Context, e *execucao) error {
	if t.agora().Sub(e.inicio) >= tetoRespostaVelha {
		return nil
	}
	nova, err := conversa.EntradaDepois(ctx, t.Pool, e.tenant, e.conv, e.c.UltimaEntradaEm)
	if err != nil {
		return fmt.Errorf("conferir entrada nova: %w", err)
	}
	if nova {
		return errRecomecar
	}
	return nil
}

func (t *Turno) enviar(ctx context.Context, e *execucao, texto string) (ia.Resultado, error) {
	item, err := t.Conversas.EnviarDoAgente(ctx, conversa.PedidoDoAgente{
		Tenant: e.tenant, Conversa: e.conv, Chave: chaveDoTurno(e.turno, strconv.Itoa(e.enviadas)), Texto: texto,
	})
	var longo *conversa.TextoLongoError
	switch {
	case errors.Is(err, conversa.ErrNaoEstaComIA) || errors.Is(err, contato.ErrBloqueado):
		e.encerrar(resultadoFiltrado, "A conversa saiu do atendimento automático")
		return recusa("A conversa não está mais com você."), nil
	case errors.Is(err, conversa.ErrJanelaFechada):
		return t.vetar(ctx, e, &Veto{Codigo: VetoJanela, ParaOModelo: "A janela de 24 h fechou."})
	case errors.As(err, &longo):
		return recusa("Mensagem longa demais para o canal; divida em partes menores."), nil
	case err != nil:
		return ia.Resultado{}, fmt.Errorf("enviar do agente: %w", err)
	}
	e.enviadas++
	e.saidas = append([]string{texto}, e.saidas...)
	if item.Status == "falhou" {
		return recusa("O canal recusou a mensagem."), nil
	}
	return ok("Mensagem enviada."), nil
}

// vetar devolve o veto ao modelo como correção; o 3º do mesmo tipo passa ao humano. Fora da IA, o turno para.
func (t *Turno) vetar(ctx context.Context, e *execucao, v *Veto) (ia.Resultado, error) {
	e.vetos = append(e.vetos, v.Codigo)
	e.contaVeto[v.Codigo]++
	if v.Codigo == VetoAtendimento {
		e.encerrar(resultadoFiltrado, "A conversa saiu do atendimento automático")
		return recusa(v.ParaOModelo), nil
	}
	if e.contaVeto[v.Codigo] >= limiteDoMesmoVeto {
		motivo, ok := motivosDoVeto[v.Codigo]
		if !ok {
			motivo = motivoFalhou
		}
		return recusa(v.ParaOModelo), t.passar(ctx, e, motivo)
	}
	return recusa(v.ParaOModelo), nil
}

// chaveDoTurno é a UUID determinística de turno + rótulo: o retry do job reusa a mesma chave e não duplica.
func chaveDoTurno(turno pgtype.UUID, rotulo string) pgtype.UUID {
	soma := sha256.Sum256(append(turno.Bytes[:], rotulo...))
	var u pgtype.UUID
	copy(u.Bytes[:], soma[:16])
	u.Bytes[6] = u.Bytes[6]&0x0f | 0x80 // versão 8: UUID com conteúdo próprio (RFC 9562)
	u.Bytes[8] = u.Bytes[8]&0x3f | 0x80
	u.Valid = true
	return u
}
