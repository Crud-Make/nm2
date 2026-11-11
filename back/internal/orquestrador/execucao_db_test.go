package orquestrador

import (
	"errors"
	"testing"
)

func TestAprovar_EnvioFalhouNaoSeAplica(t *testing.T) {
	a := novoAmbiente(t)
	a.env.status = "falhou"
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraAudiencia)
	p, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, id)
	if err != nil || p.Status != statusNaoSeAplica || p.MotivoRecusa != motivoNaoEntregue {
		t.Fatalf("envio falhou: %+v, %v", p, err)
	}
	if n := a.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND ref_id = $2 AND status = 'aberto'`, e.tenant, id); n != 0 {
		t.Fatal("aviso da proposta continua aberto")
	}
}

func TestRecusar_DuranteAExecucaoDa409(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraAudiencia)
	var errRecusa, errOutro error
	a.env.durante = func() {
		_, errRecusa = a.m.Recusar(t.Context(), e.tenant, e.outro, id, "")
		_, errOutro = a.m.Aprovar(t.Context(), e.tenant, e.outro, id)
	}
	p, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, id)
	if err != nil || p.Status != statusAprovada {
		t.Fatalf("aprovar = %+v, %v", p, err)
	}
	if !errors.Is(errRecusa, ErrJaDecidida) || !errors.Is(errOutro, ErrJaDecidida) || a.env.total() != 1 {
		t.Fatalf("durante a execução: recusa %v, outro aprovar %v, envios %d", errRecusa, errOutro, a.env.total())
	}
}

func TestAprovar_RetomaExecutandoDeQuemReservou(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraAudiencia)
	if _, err := a.pool.Exec(t.Context(), `UPDATE propostas SET status = 'executando', decidida_por = $2, decidida_em = now()
		WHERE id = $1`, id, e.usuario); err != nil {
		t.Fatal(err)
	}
	if _, err := a.m.Aprovar(t.Context(), e.tenant, e.outro, id); !errors.Is(err, ErrJaDecidida) {
		t.Fatalf("outro retomando = %v", err)
	}
	if p, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, id); err != nil || p.Status != statusAprovada {
		t.Fatalf("retomar = %+v, %v", p, err)
	}
}
