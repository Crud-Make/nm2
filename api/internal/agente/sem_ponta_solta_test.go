package agente

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// lerNaUltima roda o Leitor como a última tentativa do River.
func (c *cenario) lerNaUltima(t *testing.T, l *Leitor, mov pgtype.UUID) error {
	t.Helper()
	return l.ler(t.Context(), c.fila, processo.LerMovimentacaoArgs{TenantID: c.tenant.String(), MovimentacaoID: mov.String()}, true)
}

func (c *cenario) envelhecer(t *testing.T, mov pgtype.UUID, dias int) {
	t.Helper()
	c.exec(t, `UPDATE movimentacoes SET data_movimento = $2::date - $3::int WHERE tenant_id = $1 AND id = $4`,
		c.tenant, processo.HojeSP(horaUtil), dias, mov)
}

// conferirAConferir confere a leitura "a conferir" com o aviso da Central e nada ao cliente.
func (c *cenario) conferirAConferir(t *testing.T, mov pgtype.UUID, numero string) {
	t.Helper()
	if l, ok := c.leitura(t, mov); !ok || l.situacao != processo.LeituraAConferir {
		t.Errorf("leitura = %+v %v, quero a conferir", l, ok)
	}
	avisos := c.avisosDoTipo(t, "movimentacao_a_conferir")
	if len(avisos) != 1 || !strings.Contains(avisos[0], processo.NumeroFinal(numero)) {
		t.Errorf("avisos = %q", avisos)
	}
	if n := c.jobsDaMovimentacao(t, "movimentacao.avisar", mov); n != 0 {
		t.Errorf("a conferir enfileirou %d avisos ao cliente", n)
	}
}

// Spec 027, cenário 3: a IA recusando o conteúdo deixa a leitura "a conferir", com o aviso da Central.
func TestLeitor_RecusaDaIAFicaAConferir(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrRecusado))
	c.ligarPapeis(t, PapelLeitor)
	proc, numero := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
	mov := c.novaMovimentacao(t, proc, "Despacho.")
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	c.conferirAConferir(t, mov, numero)
}

// Spec 027, cenário 3: a falha do modelo repete; na última tentativa vira "a conferir" em vez de sumir.
func TestLeitor_TentativasAcabadasFicaAConferir(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrIndisponivel), iateste.Falha(ia.ErrIndisponivel))
	c.ligarPapeis(t, PapelLeitor)
	proc, numero := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
	mov := c.novaMovimentacao(t, proc, "Despacho.")
	l := novoLeitor(c)
	if err := c.ler(t, l, mov); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("erro = %v, quero repetir com o provedor fora", err)
	}
	if _, ok := c.leitura(t, mov); ok {
		t.Fatal("gravou leitura antes da última tentativa")
	}
	if err := c.lerNaUltima(t, l, mov); err != nil {
		t.Fatal(err)
	}
	c.conferirAConferir(t, mov, numero)
}

// Spec 027, cenário 6: nada bate com nenhum contato; a Central pede para ligar pela ficha, sem nome nem CPF.
func TestLeitor_SemClienteAvisaNaCentral(t *testing.T) {
	c := novoCenario(t, lido(t, comPartes("Fulano de Tal")))
	c.ligarPapeis(t, PapelLeitor)
	c.novoContato(t, "Maria Souza")
	proc, numero := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Autor: Fulano de Tal, CPF 123.456.789-09. Despacho.")
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	avisos := c.avisosDoTipo(t, "ligar_processo")
	if len(avisos) != 1 || !strings.Contains(avisos[0], "Processo final "+processo.NumeroFinal(numero)+" sem cliente") {
		t.Fatalf("avisos = %q, quero o de processo sem cliente", avisos)
	}
	if strings.Contains(avisos[0], "Fulano") || strings.Contains(avisos[0], "123.456") {
		t.Errorf("aviso com dado pessoal: %q", avisos[0])
	}
}

// Spec 027, cenário 5: o Leitor desligado deixa a movimentação pendente e lê quando ligam; mais de 7 dias fica a conferir.
func TestLeitor_PendenteLeQuandoLiga(t *testing.T) {
	c := novoCenario(t, lido(t, leituraOK("despacho")))
	proc, numero := c.novoProcesso(t, pgtype.UUID{})
	recente, velha := c.novaMovimentacao(t, proc, "Despacho."), c.novaMovimentacao(t, proc, "Juntada.")
	c.envelhecer(t, recente, diasPendente)
	c.envelhecer(t, velha, diasPendente+1)
	l := novoLeitor(c)
	if err := c.ler(t, l, recente); !errors.As(err, new(*rivertype.JobSnoozeError)) {
		t.Fatalf("desligado: erro = %v, quero soneca", err)
	}
	c.ligarPapeis(t, PapelLeitor)
	if err := c.ler(t, l, recente); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.leitura(t, recente); !ok {
		t.Error("a pendente não foi lida quando o Leitor ligou")
	}
	c.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1`, c.tenant)
	if err := c.ler(t, l, velha); err != nil {
		t.Fatalf("velha: erro = %v, quero a conferir sem erro", err)
	}
	c.conferirAConferir(t, velha, numero)
	if n := len(c.modelo.Pedidos()); n != 1 {
		t.Errorf("chamadas ao modelo = %d, quero 1", n)
	}
}

// Spec 027, cenário 5: o Aviso desligado deixa a novidade pendente e avisa quando ligam; mais de 7 dias não vai.
func TestAviso_PendenteAvisaQuandoLiga(t *testing.T) {
	c := novoCenarioAviso(t, true)
	c.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1 AND papel = 'aviso_cliente'`, c.tenant)
	a := c.montar()
	mov := c.lida(t, "despacho", "O juiz deu andamento.")
	if err := c.avisar(t, a, c.tenant, mov); !errors.As(err, new(*rivertype.JobSnoozeError)) || len(c.meta.enviados()) != 0 {
		t.Fatalf("desligado: erro = %v, enviados %q; quero soneca sem envio", err, c.meta.enviados())
	}
	c.ligarPapeis(t, PapelAvisoCliente)
	if err := c.avisar(t, a, c.tenant, mov); err != nil || len(c.meta.enviados()) != 1 {
		t.Fatalf("ligado: erro = %v, enviados %q; quero um envio", err, c.meta.enviados())
	}
	v := novoCenarioAviso(t, true)
	v.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1 AND papel = 'aviso_cliente'`, v.tenant)
	velha := v.lida(t, "despacho", "Andamento antigo.")
	v.envelhecer(t, velha, diasPendente+1)
	if err := v.avisar(t, v.montar(), v.tenant, velha); err != nil || len(v.meta.enviados()) != 0 {
		t.Errorf("velha: erro = %v, enviados %q; quero desistir sem envio", err, v.meta.enviados())
	}
	quero := "Fale com o cliente: o aviso do processo final " + processo.NumeroFinal(v.cnj) + " não saiu"
	if avisos := v.avisosDoTipo(t, "falar_com_cliente"); len(avisos) != 1 || !strings.HasPrefix(avisos[0], quero) {
		t.Errorf("velha: avisos = %q, quero %q", avisos, quero)
	}
}

// Spec 027, cenário 4: acabadas as tentativas do envio, nada vai ao cliente e a Central pede ao advogado.
func TestAviso_TentativasAcabadasVaoAoAdvogado(t *testing.T) {
	c := novoCenarioAviso(t, true)
	c.classificadorDe = "fora do ar"
	a := c.montar()
	mov := c.lida(t, "despacho", "O juiz deu andamento.")
	if err := c.avisar(t, a, c.tenant, mov); err == nil || len(c.avisosDoTipo(t, "falar_com_cliente")) != 0 {
		t.Fatalf("1ª tentativa: erro = %v; quero repetir sem aviso", err)
	}
	job := &river.Job[processo.AvisarMovimentacaoArgs]{JobRow: &rivertype.JobRow{Attempt: 5, MaxAttempts: 5},
		Args: processo.AvisarMovimentacaoArgs{TenantID: c.tenant.String(), MovimentacaoID: mov.String()}}
	if err := a.Work(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	quero := "Fale com o cliente: o aviso do processo final " + processo.NumeroFinal(c.cnj) + " não saiu"
	avisos := c.avisosDoTipo(t, "falar_com_cliente")
	if len(avisos) != 1 || !strings.HasPrefix(avisos[0], quero) {
		t.Errorf("avisos = %q, quero %q", avisos, quero)
	}
	if got := c.meta.enviados(); len(got) != 0 || c.avisadas(t) != 0 {
		t.Errorf("enviados %q, avisadas %d; quero nada ao cliente", got, c.avisadas(t))
	}
}

// Spec 027, cenário 3: na última tentativa, a leitura que não grava ainda abre o aviso de a conferir.
func TestLeitor_GravarFalhaNaUltimaAvisa(t *testing.T) {
	custoInvalido := lido(t, leituraOK("despacho"))
	custoInvalido.Resposta.Uso.CustoCentavos = -1 // o CHECK do banco recusa a leitura
	c := novoCenario(t, custoInvalido)
	c.ligarPapeis(t, PapelLeitor)
	proc, numero := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
	mov := c.novaMovimentacao(t, proc, "Despacho.")
	if err := c.lerNaUltima(t, novoLeitor(c), mov); err == nil {
		t.Fatal("gravou leitura com custo negativo")
	}
	if _, ok := c.leitura(t, mov); ok {
		t.Error("a leitura gravou")
	}
	if avisos := c.avisosDoTipo(t, "movimentacao_a_conferir"); len(avisos) != 1 || !strings.Contains(avisos[0], processo.NumeroFinal(numero)) {
		t.Errorf("avisos = %q, quero o de a conferir", avisos)
	}
}

func (c *cenario) ligarAbertos(t *testing.T) []string {
	t.Helper()
	var titulos []string
	linhas, err := c.pool.Query(t.Context(), `SELECT titulo FROM avisos WHERE tenant_id = $1 AND tipo = 'ligar_processo'
		AND status = 'aberto'`, c.tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		titulos = append(titulos, s)
	}
	return titulos
}

// Spec 027, cenário 6: "sem cliente" e "a quem?" no mesmo processo; o mais novo troca o aberto, nenhum é engolido.
func TestLeitor_SemClienteEHomonimosSeTrocam(t *testing.T) {
	semCliente, homonimos := comPartes("Fulano de Tal"), comPartes("Ana Paula Lima")
	for nome, ordem := range map[string][2]map[string]any{
		"sem cliente e depois homônimos": {semCliente, homonimos},
		"homônimos e depois sem cliente": {homonimos, semCliente},
	} {
		t.Run(nome, func(t *testing.T) {
			c := novoCenario(t, lido(t, ordem[0]), lido(t, ordem[1]))
			c.ligarPapeis(t, PapelLeitor)
			c.novoContato(t, "Ana Paula Lima")
			c.novoContato(t, "ANA PAULA LIMA")
			proc, numero := c.novoProcesso(t, pgtype.UUID{})
			l := novoLeitor(c)
			var titulos []string
			for _, v := range ordem {
				texto := "Parte: " + v["partes"].([]string)[0] + ". Despacho."
				if err := c.ler(t, l, c.novaMovimentacao(t, proc, texto)); err != nil {
					t.Fatal(err)
				}
				titulos = append(titulos, c.ligarAbertos(t)...)
			}
			final := processo.NumeroFinal(numero)
			if len(titulos) != 2 || titulos[0] == titulos[1] || !strings.Contains(titulos[0], final) || !strings.Contains(titulos[1], final) {
				t.Errorf("abertos depois de cada leitura = %q, quero um aberto por vez e o segundo trocando o primeiro", titulos)
			}
		})
	}
}
