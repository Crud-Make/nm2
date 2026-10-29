package agente

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas da consulta à equipe (spec 021): as rotas do contrato, com o mesmo nome e a mesma descrição (decisão 007).
const (
	ferramentaConsultarEquipe   = "consultar_equipe"
	ferramentaAtualizarConsulta = "atualizar_consulta"
	ferramentaFecharConsulta    = "fechar_consulta"
)

var (
	consultaAbrir = ia.Ferramenta{
		Nome: ferramentaConsultarEquipe, Descricao: "Pergunta à equipe do escritório o que você não pode decidir, sem passar a conversa",
		Esquema: json.RawMessage(`{"type":"object","required":["titulo","situacao","falta","tipo"],"additionalProperties":false,` +
			`"properties":{"titulo":{"type":"string","minLength":1,"maxLength":200},` +
			`"situacao":{"type":"string","minLength":1,"maxLength":4000,"description":"O que está acontecendo"},` +
			`"falta":{"type":"string","minLength":1,"maxLength":1000,"description":"O que você precisa da equipe"},` +
			`"tipo":{"type":"string","enum":["agendamento","duvida","documento","financeiro","outro"]}}}`),
	}
	consultaAtualizar = ia.Ferramenta{
		Nome: ferramentaAtualizarConsulta, Descricao: "Leva à equipe a informação que o cliente deu sobre a consulta aberta",
		Esquema: json.RawMessage(`{"type":"object","required":["texto"],"additionalProperties":false,` +
			`"properties":{"texto":{"type":"string","minLength":1,"maxLength":4000}}}`),
	}
	consultaFechar = ia.Ferramenta{
		Nome: ferramentaFecharConsulta, Descricao: "Fecha a consulta aberta quando o cliente resolveu sozinho",
		Esquema: json.RawMessage(`{"type":"object","required":["motivo"],"additionalProperties":false,` +
			`"properties":{"motivo":{"type":"string","minLength":1,"maxLength":1000}}}`),
	}
)

// Resultados que ensinam o modelo; nunca o texto da consulta ao cliente (cenário 2).
const (
	consultaAbertaParaOModelo = "Consulta aberta; a conversa continua com você. Diga ao cliente só que vai confirmar " +
		"com a equipe e volta com a resposta, sem prazo, sem causa técnica e sem o texto da consulta."
	jaTemConsultaParaOModelo = "Já existe consulta aberta nesta conversa; não abra outra. Siga o atendimento."
	semConsultaParaOModelo   = "Não há consulta aberta nesta conversa."
)

// chamarConsulta executa as três ferramentas da consulta; ok=false quando o nome não é delas.
func (t *Turno) chamarConsulta(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, bool, error) {
	var r ia.Resultado
	var err error
	switch c.Nome {
	case ferramentaConsultarEquipe:
		r, err = t.abrirConsultaNoTurno(ctx, e, c.Entrada)
	case ferramentaAtualizarConsulta:
		r, err = t.mudarConsultaNoTurno(ctx, e, c.Entrada, "texto", AtualizarConsulta, "Consulta atualizada; a equipe vai responder.")
	case ferramentaFecharConsulta:
		r, err = t.mudarConsultaNoTurno(ctx, e, c.Entrada, "motivo", FecharConsulta, "Consulta fechada.")
	default:
		return ia.Resultado{}, false, nil
	}
	return r, true, err
}

// abrirConsultaNoTurno abre pela mesma função da rota; o turno continua (cenário 1).
func (t *Turno) abrirConsultaNoTurno(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var nova NovaConsulta
	if err := json.Unmarshal(entrada, &nova); err != nil {
		return recusa("Informe titulo, situacao, falta e tipo."), nil
	}
	if e.ensaio { // o teste da tela não grava: responde como se abrisse
		if err := nova.validar(); err != nil {
			return recusaDaConsulta(err)
		}
		e.consulta = &Consulta{Status: ConsultaAguardandoEquipe, Titulo: nova.Titulo, Falta: nova.Falta}
		return ok(consultaAbertaParaOModelo), nil
	}
	c, err := AbrirConsulta(ctx, t.Pool, PedidoConsulta{Tenant: e.tenant, Conversa: e.conv, Origem: OrigemAgente, Nova: nova})
	if err != nil {
		return recusaDaConsulta(err)
	}
	e.consulta = &c
	return ok(consultaAbertaParaOModelo), nil
}

// mudarConsulta é AtualizarConsulta ou FecharConsulta: a consulta é a aberta da conversa, nunca um id do modelo.
type mudarConsulta func(ctx context.Context, pool *pgxpool.Pool, p PedidoMudanca) (Consulta, error)

// mudarConsultaNoTurno lê o campo de texto da ferramenta (texto ou motivo) e muda pela mesma função da rota.
func (t *Turno) mudarConsultaNoTurno(ctx context.Context, e *execucao, entrada json.RawMessage, campo string, mudar mudarConsulta,
	feito string) (ia.Resultado, error) {
	var in map[string]string
	if err := json.Unmarshal(entrada, &in); err != nil {
		return recusa("Informe o campo " + campo + "."), nil
	}
	if e.consulta == nil {
		return recusa(semConsultaParaOModelo), nil
	}
	if e.ensaio {
		return ok(feito), nil
	}
	c, err := mudar(ctx, t.Pool, PedidoMudanca{Tenant: e.tenant, Consulta: e.consulta.ID, Texto: in[campo]})
	if err != nil {
		return recusaDaConsulta(err)
	}
	e.consulta = nil
	if c.Aberta() {
		e.consulta = &c
	}
	return ok(feito), nil
}

// recusaDaConsulta: o que o modelo pode corrigir volta como recusa; o resto é falha do turno (o River repete).
func recusaDaConsulta(err error) (ia.Resultado, error) {
	var campo *ErroCampo
	switch {
	case errors.As(err, &campo):
		return recusa(campo.Error()), nil
	case errors.Is(err, ErrJaTemConsulta):
		return recusa(jaTemConsultaParaOModelo), nil
	case errors.Is(err, ErrConsultaForaDoEstado):
		return recusa("A consulta não está esperando isso agora; siga o atendimento."), nil
	case errors.Is(err, ErrConsultaNaoEncontrada), errors.Is(err, ErrConversaNaoEncontrada):
		return recusa(semConsultaParaOModelo), nil
	}
	return ia.Resultado{}, err
}
