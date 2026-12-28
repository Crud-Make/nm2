package agente

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// lerRetorno põe o retorno vivo no turno normal: o modelo decide manter, remarcar ou cancelar (cenário 9).
func (t *Turno) lerRetorno(ctx context.Context, e *execucao) error {
	r, err := VerRetorno(ctx, t.Pool, e.tenant, e.conv)
	if errors.Is(err, ErrSemRetorno) {
		return nil
	}
	if err != nil {
		return err
	}
	e.retorno = &r
	return nil
}

// rodarRetorno é o turno do disparo (cenário 5): a mesma condução do turno normal, com o bloco do combinado.
// O cliente que escreveu no meio fica com o turno da mensagem dele.
func (t *Turno) rodarRetorno(ctx context.Context, fila *river.Client[pgx.Tx], tent tentativa, tenant pgtype.UUID, r Retorno) error {
	return t.comTrava(ctx, tenant, r.ConversaID, func() error {
		e, err := t.abrirRetorno(ctx, tenant, r)
		if err != nil || e == nil {
			return err
		}
		e.fila = fila
		if _, err := t.concluir(ctx, fila, tent, e); err != nil {
			return err
		}
		return t.depoisDoRetorno(ctx, e)
	})
}

// depoisDoRetorno registra se a mensagem saiu; turno que terminou sem enviar (vetado, janela, filtrado) abre aviso na
// Central (cenário 8). O cliente que escreveu no meio já tem o turno dele: sem aviso.
func (t *Turno) depoisDoRetorno(ctx context.Context, e *execucao) error {
	saiu := e.enviadas > 0
	logDisparado(ctx, e.tenant, e.conv, e.combinado.ID, saiu, e.motivo.codigo)
	if saiu || e.motivo == fimClienteEscreveu {
		return nil
	}
	err := aviso.Abrir(ctx, t.Pool, aviso.Novo{
		TenantID: e.tenant, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Atencao, RefTipo: "conversa", RefID: e.conv,
		Titulo: "Retorno combinado não saiu", Corpo: "O atendimento automático não mandou a mensagem do retorno; fale com o cliente.",
	})
	if err != nil {
		return fmt.Errorf("aviso do retorno que não saiu: %w", err)
	}
	return nil
}

// abrirRetorno abre o turno do retorno; nil sem erro quando não há o que fazer (turno já fechado, agente desligado).
func (t *Turno) abrirRetorno(ctx context.Context, tenant pgtype.UUID, r Retorno) (*execucao, error) {
	c, err := conversa.ContextoDoAgente(ctx, t.Pool, tenant, r.ConversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("contexto do retorno: %w", err)
	}
	q := db.New(t.Pool)
	papel, err := q.LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelAtendimento})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !papel.Ligado) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler papel do retorno: %w", err)
	}
	papel, agente, err := t.papelDoDisparo(ctx, tenant, c, papel)
	if err != nil {
		return nil, err
	}
	turno, err := q.AbrirTurnoDoRetorno(ctx, db.AbrirTurnoDoRetornoParams{
		TenantID: tenant, ConversaID: r.ConversaID, RetornoID: r.ID, VersaoID: papel.VersaoID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir turno do retorno: %w", err)
	}
	e := &execucao{tenant: tenant, conv: r.ConversaID, turno: turno, c: c, papel: papel, agente: agente, inicio: t.agora(),
		contaVeto: map[string]int{}, combinado: &r}
	e.rajada, e.audio = rajada(c.Mensagens)
	if m, para := filtroDoDisparo(c); para {
		e.encerrar(resultadoFiltrado, m)
		return e, nil
	}
	if e.saidas, err = conversa.UltimasSaidas(ctx, t.Pool, tenant, r.ConversaID); err != nil {
		return nil, fmt.Errorf("últimas saídas: %w", err)
	}
	return e, t.lerConsulta(ctx, e) // a consulta aberta libera a promessa de verificar (spec 021)
}

// filtroDoDisparo: no retorno não haver mensagem pendente é o normal; só canal, atendimento, bloqueio e celular param.
func filtroDoDisparo(c conversa.Contexto) (motivo, bool) {
	switch {
	case c.CanalCaiu:
		return fimCanal, true
	case c.Atendimento != atendimentoIA:
		return fimForaDaIA, true
	case c.Bloqueado:
		return fimBloqueado, true
	case c.CelularEmUso:
		return fimCelular, true
	}
	return motivo{}, false
}

// blocoDoRetorno vai no contexto volátil: o combinado no disparo (cenário 5) ou o retorno agendado (cenário 9).
func blocoDoRetorno(e *execucao, agora time.Time) string {
	var b strings.Builder
	if r := e.combinado; r != nil {
		fmt.Fprintf(&b, "\n## Retorno combinado\nHá %s você combinou com o cliente: %s (motivo: %s).\n",
			ha(agora.Sub(r.CriadoEm)), r.Prometido, r.Motivo)
		if texto, em, tem := ultimaDoCliente(e.c.Mensagens); tem {
			fmt.Fprintf(&b, "A última mensagem do cliente foi %q, há %s.\n", texto, ha(agora.Sub(em)))
		}
		b.WriteString("Chegou a hora: escreva ao cliente retomando o que foi combinado.\n")
	}
	if r := e.retorno; r != nil {
		fmt.Fprintf(&b, "\n## Retorno agendado\nPara %s: %s. Combinado com o cliente: %s.\n"+
			"Se o cliente já resolveu ou o combinado mudou, use remarcar_retorno ou cancelar_retorno; não agende outro.\n",
			dataDoEscritorio(r.ParaQuando), r.Motivo, r.Prometido)
	}
	return b.String()
}

func ultimaDoCliente(ms []conversa.MensagemDoContexto) (string, time.Time, bool) {
	for i := len(ms) - 1; i >= 0; i-- {
		if ms[i].Direcao == "entrada" {
			return ms[i].Texto, ms[i].EnviadaEm, true
		}
	}
	return "", time.Time{}, false
}

// ha escreve o tempo passado como se fala: dias, horas ou minutos.
func ha(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%d dias", int(d.Hours()/24))
	case d >= 24*time.Hour:
		return "1 dia"
	case d >= 2*time.Hour:
		return fmt.Sprintf("%d horas", int(d.Hours()))
	case d >= time.Hour:
		return "1 hora"
	}
	return fmt.Sprintf("%d minutos", int(d.Minutes()))
}
