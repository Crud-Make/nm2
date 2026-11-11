package agente

import (
	"errors"
	"strings"
	"testing"

	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 018, cenário 12, no Leitor: chave recusada não repete, abre um aviso crítico só e a movimentação fica sem leitura.
func TestLeitor_ChaveRecusadaAvisaNaCentral(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrChaveRecusada), iateste.Falha(ia.ErrChaveRecusada))
	c.ligarPapeis(t, PapelLeitor)
	proc, _ := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
	l := novoLeitor(c)
	for _, texto := range []string{"Despacho.", "Decisão."} {
		mov := c.novaMovimentacao(t, proc, texto)
		err := c.ler(t, l, mov)
		if !errors.As(err, new(*rivertype.JobCancelError)) || !errors.Is(err, ia.ErrChaveRecusada) {
			t.Errorf("erro = %v, quero cancelar com a chave recusada", err)
		}
		if _, ok := c.leitura(t, mov); ok {
			t.Error("gravou leitura sem a IA")
		}
	}
	avisos := c.avisosDoTipo(t, string(aviso.AgenteFalhou))
	if len(avisos) != 1 || !strings.HasPrefix(avisos[0], aviso.TituloChaveIARecusada) || !strings.Contains(avisos[0], "ficha do processo") {
		t.Errorf("avisos = %q, quero um só da chave recusada, dizendo como recuperar", avisos)
	}
}

// Cenário 37 e spec 023: no teto do mês, o Leitor e o Aviso ao cliente não chamam o modelo nem enviam.
func TestPapeis_TetoParaLeitorEAviso(t *testing.T) {
	c := novoCenario(t, lido(t, leituraOK("despacho")))
	c.ligarPapeis(t, PapelLeitor)
	definirTeto(t, c.pool, c.tenant, 0.01)
	c.turno.consumo.somar(t.Context(), c.tenant, 5)
	proc, _ := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
	mov := c.novaMovimentacao(t, proc, "Despacho.")
	if err := c.ler(t, novoLeitor(c), mov); !errors.As(err, new(*rivertype.JobSnoozeError)) {
		t.Fatalf("Leitor no teto: erro = %v, quero soneca (spec 027, cenário 5)", err)
	}
	if _, ok := c.leitura(t, mov); ok || len(c.modelo.Pedidos()) != 0 {
		t.Errorf("Leitor no teto: leitura %v, %d chamadas ao modelo", ok, len(c.modelo.Pedidos()))
	}
	v := novoCenarioAviso(t, true)
	definirTeto(t, v.pool, v.tenant, 0.01)
	v.turno.consumo.somar(t.Context(), v.tenant, 5)
	lida := v.lida(t, "despacho", "Saiu um despacho.")
	a := v.montar()
	a.vetos = NewVetos(v.modelo)
	if err := v.avisar(t, a, v.tenant, lida); !errors.As(err, new(*rivertype.JobSnoozeError)) {
		t.Fatalf("Aviso no teto: erro = %v, quero soneca (spec 027, cenário 5)", err)
	}
	if len(v.meta.enviados()) != 0 || v.avisadas(t) != 0 || len(v.modelo.Pedidos()) != 0 {
		t.Errorf("Aviso no teto: enviados %q, avisadas %d, %d chamadas ao modelo", v.meta.enviados(), v.avisadas(t),
			len(v.modelo.Pedidos()))
	}
}
