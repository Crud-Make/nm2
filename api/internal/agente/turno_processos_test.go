package agente

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 026, cenários 12-19 e falha 21: a consulta do andamento pelo turno do Atendimento.

const (
	cpfDoCliente = "529.982.247-25"
	cpfDeOutro   = "111.444.777-35"
	cnjDoCliente = "00012345620268260100"
)

func chamarConsulta(id string) ia.Chamada {
	return ia.Chamada{ID: id, Nome: ferramentaProcessos, Entrada: json.RawMessage(`{}`)}
}

func chamarCPF(id, cpf string) ia.Chamada {
	return ia.Chamada{ID: id, Nome: ferramentaConfirmarCPF, Entrada: json.RawMessage(fmt.Sprintf(`{"cpf":%q}`, cpf))}
}

// comChaveCPF liga a conferência do CPF no turno do cenário.
func (c *cenario) comChaveCPF(t *testing.T) contato.ChaveCPF {
	t.Helper()
	k, err := contato.NovaChaveCPF(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("c"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	c.turno.ChaveCPF = k
	return k
}

func (c *cenario) contatoDa(t *testing.T, conv pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT contato_id FROM conversas WHERE id = $1`, conv).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// processo liga ao contato um processo com duas movimentações do e-mail: a antiga já lida (resumo ao cliente) e com
// prazo; a nova, longa e sem leitura.
func (c *cenario) processo(t *testing.T, contatoID pgtype.UUID, cnj string, segredo bool) {
	t.Helper()
	var id, lida pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por,
		segredo_justica, parte_contraria) VALUES ($1, $2, $3, 'equipe', $4, 'Banco X') RETURNING id`,
		c.tenant, cnj, contatoID, segredo).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	mov := `INSERT INTO movimentacoes (tenant_id, processo_id, origem, data_movimento, texto, recebido_em, email_id_externo,
		remetente, assunto) VALUES ($1, $2, 'email', current_date - $3::int, $4, now(), uuidv7()::text, 'tj', 'mov') RETURNING id`
	if err := c.pool.QueryRow(t.Context(), mov, c.tenant, id, 10, "texto bruto do despacho").Scan(&lida); err != nil {
		t.Fatal(err)
	}
	c.exec(t, `INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente)
		VALUES ($1, $2, 'lida', 'despacho', 'nota da equipe', 'O juiz pediu documentos')`, c.tenant, lida)
	c.exec(t, `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
		VALUES ($1, $2, 15, false, current_date + 20)`, c.tenant, lida)
	c.exec(t, mov, c.tenant, id, 1, "Intimação: "+strings.Repeat("a", 3000))
}

// resultados devolve, na ordem, o conteúdo das ferramentas que o modelo recebeu.
func (c *cenario) resultados() []string {
	var rs []string
	for _, m := range c.modelo.Pedidos()[len(c.modelo.Pedidos())-1].Mensagens {
		for _, r := range m.Resultados {
			rs = append(rs, r.Conteudo)
		}
	}
	return rs
}

// Cenários 12, 15, 17 e falha 20: pede o CPF, confirma e lê só o andamento, sem prazo, segredo nem o CPF.
func TestTurno_ConsultaComCPFConfirmado(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(chamarConsulta("1")), iateste.Chamadas(chamarCPF("2", cpfDoCliente)),
		iateste.Chamadas(chamarConsulta("3")), iateste.Chamadas(enviarTexto("4", "Saiu um despacho.")), iateste.Texto(""))
	k := c.comChaveCPF(t)
	conv := c.receber(t, "5511900260001", "como está meu processo?")
	cliente := c.contatoDa(t, conv)
	if _, err := contato.DefinirCPF(t.Context(), c.pool, k, c.tenant, cliente, cpfDoCliente); err != nil {
		t.Fatal(err)
	}
	c.processo(t, cliente, cnjDoCliente, false)
	c.processo(t, cliente, "00099995620268260100", true)
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	rs := c.resultados()
	if len(rs) != 4 || rs[0] != pedirCPF || rs[1] != cpfConfirmado {
		t.Fatalf("resultados = %q, quero pedir CPF, confirmado e a consulta", rs)
	}
	conferirAndamento(t, rs[2])
	if at, _ := c.atendimento(t, conv); at != "ia" {
		t.Errorf("atendimento = %s, quero ia: o agente respondeu", at)
	}
}

// conferirAndamento: só o processo sem segredo, o e-mail cortado em 2.000 caracteres, a lida pelo resumo ao cliente
// e nada de prazo, nota, segredo ou CPF.
func conferirAndamento(t *testing.T, consulta string) {
	t.Helper()
	var itens []struct {
		NumeroFinal, Situacao string
		Movimentacoes         []struct{ Tipo, Texto string }
	}
	if err := json.Unmarshal([]byte(consulta), &itens); err != nil || len(itens) != 1 || len(itens[0].Movimentacoes) != 2 {
		t.Fatalf("consulta = %s (%v), quero só o processo sem segredo, com 2 movimentações", consulta, err)
	}
	p := itens[0]
	if p.NumeroFinal != "1234" || p.Situacao != "ativo" || len([]rune(p.Movimentacoes[0].Texto)) != 2000 {
		t.Errorf("processo = %s/%s, e-mail com %d caracteres; quero 1234, ativo e 2000", p.NumeroFinal, p.Situacao,
			len([]rune(p.Movimentacoes[0].Texto)))
	}
	if m := p.Movimentacoes[1]; m.Texto != "O juiz pediu documentos" || m.Tipo != "despacho" {
		t.Errorf("movimentação lida = %+v, quero o resumo ao cliente e o tipo", m)
	}
	for _, proibido := range []string{"52998224725", "529.982", "dataLimite", "prazo", "segredo", "9999", "nota da equipe", "texto bruto"} {
		if strings.Contains(consulta, proibido) {
			t.Errorf("a consulta ao modelo leva %q", proibido)
		}
	}
}

// Cenário 13: a 3ª errada passa com "CPF não confere"; o CPF não volta ao modelo.
func TestTurno_TerceiroCPFErradoPassa(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(chamarCPF("1", cpfDeOutro)), iateste.Chamadas(chamarCPF("2", cpfDeOutro)),
		iateste.Chamadas(chamarCPF("3", cpfDeOutro)))
	k := c.comChaveCPF(t)
	conv := c.receber(t, "5511900260002", "meu cpf é 111.444.777-35")
	cliente := c.contatoDa(t, conv)
	if _, err := contato.DefinirCPF(t.Context(), c.pool, k, c.tenant, cliente, cpfDoCliente); err != nil {
		t.Fatal(err)
	}
	c.processo(t, cliente, cnjDoCliente, false)
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimCPFNaoConfere.texto {
		t.Errorf("atendimento = %s (%s), quero passar com %q", at, motivo, fimCPFNaoConfere.texto)
	}
	for _, r := range c.resultados() {
		if strings.Contains(r, "529") || strings.Contains(r, "111") {
			t.Errorf("resultado %q fala dígito do CPF", r)
		}
	}
}

// Cenários 13 e 14: sem processo, sem CPF no cadastro ou com o dia bloqueado, a 1ª consulta já passa, sem pedir o CPF;
// o processo.consultado.v1 leva o resultado e nada do CPF nem do número.
func TestTurno_ConsultaQueNaoPedeCPFPassa(t *testing.T) {
	casos := []struct {
		nome, cliente, cpf string
		ligado, bloqueado  bool
		quero              motivo
		evento             string
	}{
		{"sem processo", "5511900260003", cpfDoCliente, false, false, fimSemProcesso, "sem_processo"},
		{"sem CPF no cadastro", "5511900260004", "", true, false, fimSemCPF, "sem_cpf"},
		{"bloqueado hoje", "5511900260007", cpfDoCliente, true, true, fimCPFNaoConfere, "bloqueado"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			eventos := capturarConsultas(t)
			c := novoCenario(t, iateste.Chamadas(chamarConsulta("1")))
			k := c.comChaveCPF(t)
			conv := c.receber(t, caso.cliente, "como está meu processo?")
			cliente := c.contatoDa(t, conv)
			if caso.cpf != "" {
				if _, err := contato.DefinirCPF(t.Context(), c.pool, k, c.tenant, cliente, caso.cpf); err != nil {
					t.Fatal(err)
				}
			}
			if caso.ligado {
				c.processo(t, cliente, cnjDoCliente, false)
			}
			if caso.bloqueado {
				c.exec(t, `UPDATE conversas SET cpf_bloqueado_ate = now() + interval '1 hour' WHERE id = $1`, conv)
			}
			if err := c.rodar(t, conv, 1); err != nil {
				t.Fatal(err)
			}
			if at, m := c.atendimento(t, conv); at != "aguardando_humano" || m != caso.quero.texto {
				t.Errorf("atendimento = %s (%s), quero passar com %q", at, m, caso.quero.texto)
			}
			if n := len(c.modelo.Pedidos()); n != 1 {
				t.Errorf("chamadas ao modelo = %d, quero 1: passa sem pedir o CPF", n)
			}
			if got := eventos(); !slices.Equal(got, []string{caso.evento}) {
				t.Errorf("eventos = %q, quero [%s]", got, caso.evento)
			}
		})
	}
}

// Cenário 18 e falha 21: só processo em segredo passa sem dizer nada; consulta que falha passa à equipe.
func TestTurno_SegredoEFalhaPassam(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(chamarCPF("1", cpfDoCliente)), iateste.Chamadas(chamarConsulta("2")))
	k := c.comChaveCPF(t)
	conv := c.receber(t, "5511900260005", "como está meu processo?")
	cliente := c.contatoDa(t, conv)
	if _, err := contato.DefinirCPF(t.Context(), c.pool, k, c.tenant, cliente, cpfDoCliente); err != nil {
		t.Fatal(err)
	}
	c.processo(t, cliente, cnjDoCliente, true)
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if _, motivo := c.atendimento(t, conv); motivo != fimSegredo.texto {
		t.Errorf("segredo: motivo = %q, quero %q", motivo, fimSegredo.texto)
	}
	falha := novoCenario(t, iateste.Chamadas(chamarCPF("1", cpfDoCliente)))
	conv = falha.receber(t, "5511900260006", "meu cpf é esse")
	if _, err := contato.DefinirCPF(t.Context(), falha.pool, k, falha.tenant, falha.contatoDa(t, conv), cpfDoCliente); err != nil {
		t.Fatal(err)
	}
	if err := falha.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, motivo := falha.atendimento(t, conv); at != "aguardando_humano" || motivo != motivoFalhou {
		t.Errorf("turno sem CPF_CHAVE: %s (%s), quero passar como falha", at, motivo)
	}
}

// Cenário 19: no teste da tela as ferramentas não consultam nada e devolvem que pediriam o CPF.
func TestTestar_ConsultaNaoRoda(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(chamarConsulta("1"), chamarCPF("2", cpfDoCliente)),
		iateste.Chamadas(enviarTexto("3", "Pode me informar seu CPF?")), iateste.Texto(""))
	antes := c.contagem(t)
	code, _ := c.telaDeTeste(t, true).testar(t, "admin-a", "como está meu processo?", "publicada")
	if code != 200 {
		t.Fatalf("testar = %d", code)
	}
	if rs := c.resultados(); len(rs) < 2 || rs[0] != noEnsaio || rs[1] != noEnsaio {
		t.Errorf("resultados = %q, quero %q nas duas", rs, noEnsaio)
	}
	if depois := c.contagem(t); depois != antes {
		t.Errorf("o teste gravou: %s → %s", antes, depois)
	}
}

// O cliente identificado só recebe o processo dele: o de outro cliente do mesmo escritório não entra na consulta.
func TestTurno_ConsultaNaoTrazProcessoDeOutroCliente(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(chamarCPF("1", cpfDoCliente)), iateste.Chamadas(chamarConsulta("2")),
		iateste.Chamadas(enviarTexto("3", "Saiu um despacho.")), iateste.Texto(""))
	k := c.comChaveCPF(t)
	outra := c.receber(t, "5511900260009", "oi")
	c.processo(t, c.contatoDa(t, outra), "00077775620268260100", false)
	conv := c.receber(t, "5511900260001", "como está meu processo?")
	cliente := c.contatoDa(t, conv)
	if _, err := contato.DefinirCPF(t.Context(), c.pool, k, c.tenant, cliente, cpfDoCliente); err != nil {
		t.Fatal(err)
	}
	c.processo(t, cliente, cnjDoCliente, false)
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	rs := c.resultados()
	if len(rs) < 2 {
		t.Fatalf("resultados = %q", rs)
	}
	conferirAndamento(t, rs[1])
	if strings.Contains(rs[1], "7777") {
		t.Errorf("a consulta leva o processo do outro cliente: %s", rs[1])
	}
}
