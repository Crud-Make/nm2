package agente

import (
	"context"
	"errors"
	"fmt"
)

// Consulta que o sistema abre no 2º veto de promessa: o resumo é a mensagem barrada (cenário 4).
const (
	tituloConsultaDoVeto = "Promessa de verificar com a equipe"
	faltaConsultaDoVeto  = "Confirmar o que o atendimento automático disse ao cliente que ia verificar com a equipe."
)

// conferir: no 2º veto de promessa sem consulta, o sistema abre a consulta e confere de novo (cenário 4).
func (t *Turno) conferir(ctx context.Context, e *execucao, texto string) (*Veto, error) {
	veto, err := t.conferirUmaVez(ctx, e, texto)
	if err != nil || veto == nil || veto.Codigo != VetoConsulta || e.contaVeto[VetoConsulta] < 1 {
		return veto, err
	}
	e.vetos = append(e.vetos, VetoConsulta)
	e.contaVeto[VetoConsulta]++
	if err := t.abrirConsultaPeloVeto(ctx, e, texto); err != nil {
		return nil, err
	}
	return t.conferirUmaVez(ctx, e, texto)
}

func (t *Turno) conferirUmaVez(ctx context.Context, e *execucao, texto string) (*Veto, error) {
	veto, uso, err := t.vetos.Conferir(ctx, Rascunho{
		Texto: texto, Atendimento: e.c.Atendimento, Bloqueado: e.c.Bloqueado, JanelaAberta: e.c.JanelaAberta,
		DoCliente: e.rajada, UltimasSaidas: e.saidas, Material: e.material,
		TemRetorno: e.retorno != nil || e.agendouRetorno, TemConsulta: e.consulta != nil,
		ConsultaEsperandoEquipe: e.consulta != nil && e.consulta.Status == ConsultaAguardandoEquipe,
	})
	e.somar(uso)
	if err != nil {
		return nil, fmt.Errorf("vetos: %w", err)
	}
	return veto, nil
}

// abrirConsultaPeloVeto abre a consulta de origem veto; a que outro turno abriu no meio também serve.
func (t *Turno) abrirConsultaPeloVeto(ctx context.Context, e *execucao, texto string) error {
	nova := NovaConsulta{Titulo: tituloConsultaDoVeto, Situacao: cortar(texto, situacaoMaxima), Falta: faltaConsultaDoVeto, Tipo: "outro"}
	if e.ensaio {
		e.consulta = &Consulta{Status: ConsultaAguardandoEquipe, Origem: OrigemVeto, Titulo: nova.Titulo, Falta: nova.Falta}
		return nil
	}
	c, err := AbrirConsulta(ctx, t.Pool, PedidoConsulta{Tenant: e.tenant, Conversa: e.conv, Origem: OrigemVeto, Nova: nova})
	if errors.Is(err, ErrJaTemConsulta) {
		return t.lerConsulta(ctx, e)
	}
	if err != nil {
		return fmt.Errorf("consulta do veto: %w", err)
	}
	e.consulta = &c
	return nil
}
