package agente

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// Spec 021: a conversa que sai do agente (assumir, passar, opt-out) fecha a consulta aberta na mesma transação.

// fechamentoDaConsulta lê o status da consulta, quem fechou e o aviso aberto da conversa.
func fechamentoDaConsulta(t *testing.T, pool *pgxpool.Pool, id pgtype.UUID) (status, quem string, avisosAbertos int) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `SELECT c.status, coalesce((SELECT quem FROM eventos_consulta e WHERE e.consulta_id = c.id
		AND e.tipo = 'fechada'), ''), (SELECT count(*) FROM avisos a WHERE a.tenant_id = c.tenant_id AND a.tipo = 'consulta_equipe'
		AND a.ref_id = c.conversa_id AND a.status = 'aberto') FROM consultas c WHERE c.id = $1`, id).Scan(&status, &quem, &avisosAbertos)
	if err != nil {
		t.Fatal(err)
	}
	return status, quem, avisosAbertos
}

// Assumir pela caixa, com o gancho que o main liga: a consulta fecha como assumida, sem cobrança depois e fora do filtro.
func TestConsulta_AssumirPelaCaixaFecha(t *testing.T) {
	a := novoAmbiente(t)
	conversas := conversa.New(a.pool, nil)
	conversas.QuandoAssumir(CancelarAoAssumir)
	a.h = servidor.New(nil, "dev", conversas.RotasCaixa(a.sessoes, usuario.New(a.pool).Nomes)...)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	if resp := a.chamar(t, http.MethodPost, "/v1/conversas/"+conv.String()+"/assumir", "atend-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("assumir = %d %s", resp.Code, resp.Body)
	}
	if status, quem, avisos := fechamentoDaConsulta(t, a.pool, id); status != ConsultaAssumida || quem != QuemEquipe || avisos != 0 {
		t.Errorf("consulta = %s por %s, avisos abertos %d; quero assumida pela equipe sem aviso", status, quem, avisos)
	}
	if n := testebanco.Eventos(t, a.pool, a.tenantA, EventoConsultaFechada); n != 1 {
		t.Errorf("%s no barramento = %d, quero 1", EventoConsultaFechada, n)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE consultas SET aguardando_desde = now() - interval '30 hours' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := CobrarConsultas(t.Context(), a.pool); err != nil {
		t.Fatal(err)
	}
	var cobrancas int
	if err := a.pool.QueryRow(t.Context(), `SELECT cobrancas FROM consultas WHERE id = $1`, id).Scan(&cobrancas); err != nil || cobrancas != 0 {
		t.Errorf("cobranças depois de fechada = %d (%v), quero 0", cobrancas, err)
	}
	p, err := conversa.ListarConversas(t.Context(), a.pool, a.tenantA, conversa.Filtro{ComConsulta: true})
	if err != nil || len(p.Conversas) != 0 {
		t.Errorf("filtro com consulta = %d conversas (%v), quero 0", len(p.Conversas), err)
	}
}

// Passar pela rota /passar, com o gancho que o main liga: a consulta fecha como assumida pelo sistema.
func TestConsulta_PassarPelaRotaFecha(t *testing.T) {
	a := novoAmbiente(t)
	conversas := conversa.New(a.pool, nil)
	conversas.QuandoPassar(FecharConsultaAoPassar)
	a.h = servidor.New(nil, "dev", conversas.RotasCaixa(a.sessoes, usuario.New(a.pool).Nomes)...)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	if resp := a.chamar(t, http.MethodPost, "/v1/conversas/"+conv.String()+"/passar", "atend-a", `{"motivo":"Caso novo"}`); resp.Code != http.StatusOK {
		t.Fatalf("passar = %d %s", resp.Code, resp.Body)
	}
	if status, quem, avisos := fechamentoDaConsulta(t, a.pool, id); status != ConsultaAssumida || quem != QuemSistema || avisos != 0 {
		t.Errorf("consulta = %s por %s, avisos abertos %d; quero assumida pelo sistema sem aviso", status, quem, avisos)
	}
}

// Opt-out: a consulta fecha como cancelada pelo sistema; a do outro escritório fica.
func TestConsulta_OptOutCancela(t *testing.T) {
	a := novoAmbiente(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	daB := consultaAberta(t, a.pool, a.tenantB, conversaDoRetorno(t, a.pool, a.tenantB))
	err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error { return CancelarPorOptOut(t.Context(), tx, a.tenantA, conv) })
	if err != nil {
		t.Fatal(err)
	}
	if status, quem, _ := fechamentoDaConsulta(t, a.pool, id); status != ConsultaCancelada || quem != QuemSistema {
		t.Errorf("consulta = %s por %s, quero cancelada pelo sistema", status, quem)
	}
	if status, _, _ := fechamentoDaConsulta(t, a.pool, daB); status != ConsultaAguardandoEquipe {
		t.Errorf("a consulta do B = %s, quero intocada", status)
	}
}
