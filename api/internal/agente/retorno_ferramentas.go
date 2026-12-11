package agente

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas do retorno (spec 028): as rotas do contrato, com o mesmo nome e a mesma descrição (decisão 007).
const (
	ferramentaAgendarRetorno  = "agendar_retorno"
	ferramentaRemarcarRetorno = "remarcar_retorno"
	ferramentaCancelarRetorno = "cancelar_retorno"
)

var esquemaRetorno = json.RawMessage(`{"type":"object","required":["motivo","paraQuando","prometido"],` +
	`"additionalProperties":false,"properties":{"motivo":{"type":"string","minLength":1,"maxLength":500},` +
	`"paraQuando":{"type":"string","format":"date-time","description":"Data e hora absolutas, com fuso"},` +
	`"prometido":{"type":"string","minLength":1,"maxLength":1000}}}`)

var (
	retornoAgendar = ia.Ferramenta{
		Nome: ferramentaAgendarRetorno, Esquema: esquemaRetorno,
		Descricao: "Agenda o retorno que você combinou com o cliente, com data e hora absolutas",
	}
	retornoRemarcar = ia.Ferramenta{
		Nome: ferramentaRemarcarRetorno, Esquema: esquemaRetorno,
		Descricao: "Muda a data do retorno já agendado quando o combinado mudou",
	}
	retornoCancelar = ia.Ferramenta{
		Nome: ferramentaCancelarRetorno, Descricao: "Cancela o retorno agendado quando ele não faz mais sentido",
		Esquema: json.RawMessage(`{"type":"object","required":["motivo"],"additionalProperties":false,` +
			`"properties":{"motivo":{"type":"string","minLength":1,"maxLength":500}}}`),
	}
)

// chamarRetorno executa as três ferramentas do retorno; outro nome segue para chamarTrocar.
func (t *Turno) chamarRetorno(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	switch c.Nome {
	case ferramentaAgendarRetorno:
		return t.gravarRetornoNoTurno(ctx, e, c.Entrada, AgendarRetorno)
	case ferramentaRemarcarRetorno:
		return t.gravarRetornoNoTurno(ctx, e, c.Entrada, RemarcarRetorno)
	case ferramentaCancelarRetorno:
		return t.cancelarRetornoNoTurno(ctx, e, c.Entrada)
	}
	return t.chamarTrocar(ctx, e, c)
}

// gravarRetornoNoTurno agenda ou remarca pela mesma função da rota; a recusa volta ao modelo ensinando (cenários 2 e 3).
func (t *Turno) gravarRetornoNoTurno(ctx context.Context, e *execucao, entrada json.RawMessage, gravar gravarRetorno) (ia.Resultado, error) {
	var in struct {
		Motivo, Prometido string
		ParaQuando        time.Time
	}
	if err := json.Unmarshal(entrada, &in); err != nil {
		return recusa("Informe motivo, paraQuando (data e hora absolutas, com fuso) e prometido."), nil
	}
	novo := NovoRetorno{Motivo: in.Motivo, Prometido: in.Prometido, ParaQuando: in.ParaQuando}
	if e.ensaio { // o teste da tela não grava: responde como se agendasse
		if err := novo.validar(t.agora()); err != nil {
			return recusaDoRetorno(err)
		}
		e.agendouRetorno = true
		return ok("Retorno agendado para " + dataDoEscritorio(novo.ParaQuando) + "."), nil
	}
	r, err := gravar(ctx, t.Pool, e.fila, PedidoRetorno{Tenant: e.tenant, Conversa: e.conv, Novo: novo}, t.agora())
	if err != nil {
		return recusaDoRetorno(err)
	}
	e.retorno, e.agendouRetorno = &r, true
	return ok("Retorno agendado para " + dataDoEscritorio(r.ParaQuando) + ". Não agende outro."), nil
}

// cancelarRetornoNoTurno: o cliente resolveu antes, ou o combinado caiu (cenário 9).
func (t *Turno) cancelarRetornoNoTurno(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Motivo string }
	if err := json.Unmarshal(entrada, &in); err != nil {
		return recusa("Informe o motivo do cancelamento, até 500 caracteres."), nil
	}
	if e.ensaio {
		return ok("Retorno cancelado."), nil
	}
	if _, err := CancelarRetorno(ctx, t.Pool, e.tenant, e.conv, pgtype.UUID{}, in.Motivo); err != nil {
		return recusaDoRetorno(err)
	}
	e.retorno = nil
	return ok("Retorno cancelado."), nil
}

// recusaDoRetorno: o que o modelo pode corrigir volta como recusa; o resto é falha do turno (o River repete).
func recusaDoRetorno(err error) (ia.Resultado, error) {
	var ja *JaTemRetornoError
	var fora *ForaDaFaixaError
	var campo *ErroCampo
	switch {
	case errors.As(err, &ja):
		return recusa(ja.Error() + ". Para mudar a data, use remarcar_retorno; senão, encerre o turno."), nil
	case errors.As(err, &fora):
		return recusa(fora.Error() + " Chame de novo com data e hora absolutas, com fuso, dentro da faixa."), nil
	case errors.As(err, &campo):
		return recusa(campo.Error()), nil
	case errors.Is(err, ErrLeadPerdido):
		return recusa("O lead está perdido: não agende retorno. Atenda o cliente se ele escrever e encerre o turno."), nil
	case errors.Is(err, ErrSemRetorno), errors.Is(err, ErrConversaNaoEncontrada):
		return recusa("Não há retorno agendado nesta conversa."), nil
	}
	return ia.Resultado{}, err
}
