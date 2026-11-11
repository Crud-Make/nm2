package agente

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
)

func comPartes(partes ...string) map[string]any {
	v := leituraOK("despacho")
	v["partes"] = partes
	return v
}

func (c *cenario) clienteDoProcesso(t *testing.T, proc pgtype.UUID) (pgtype.UUID, string) {
	t.Helper()
	var contato pgtype.UUID
	var por string
	if err := c.pool.QueryRow(t.Context(), `SELECT contato_id, ligado_por FROM processos WHERE tenant_id = $1 AND id = $2`,
		c.tenant, proc).Scan(&contato, &por); err != nil {
		t.Fatal(err)
	}
	return contato, por
}

// Cenário 29a: nome completo igual (sem acento e sem caixa) a um único contato liga sozinho, e o aviso segue.
func TestLeitor_LigaPeloNomeUnico(t *testing.T) {
	c := novoCenario(t, lido(t, comPartes("JOSE  DA SILVA", "Banco Exemplo S.A.")))
	c.ligarPapeis(t, PapelLeitor)
	jose := c.novoContato(t, "José da Silva")
	c.novoContato(t, "José Silva") // parecido não conta
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Autor: JOSE DA SILVA. Réu: Banco Exemplo S.A. Despacho.")
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	if got, por := c.clienteDoProcesso(t, proc); got != jose || por != "agente_nome" {
		t.Errorf("cliente = %v por %q, quero o José por agente_nome", got, por)
	}
	if n := c.jobsDaMovimentacao(t, "movimentacao.avisar", mov); n != 1 {
		t.Errorf("jobs do aviso = %d, quero 1", n)
	}
}

// Cenário 29a: dois contatos com o mesmo nome não ligam; a Central pede a escolha com os nomes.
func TestLeitor_HomonimoPedeEscolha(t *testing.T) {
	c := novoCenario(t, lido(t, comPartes("Ana Paula Lima")))
	c.ligarPapeis(t, PapelLeitor)
	c.novoContato(t, "Ana Paula Lima")
	c.novoContato(t, "ANA PAULA LIMA")
	proc, numero := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Autora: Ana Paula Lima. Despacho.")
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	if got, por := c.clienteDoProcesso(t, proc); got.Valid || por != "ninguem" {
		t.Errorf("ligou o homônimo: %v por %q", got, por)
	}
	avisos := c.avisosDoTipo(t, "ligar_processo")
	if len(avisos) != 1 || !strings.Contains(avisos[0], numero[3:7]) || !strings.Contains(avisos[0], "ANA PAULA LIMA") {
		t.Errorf("avisos = %q", avisos)
	}
	if n := c.jobsDaMovimentacao(t, "movimentacao.avisar", mov); n != 0 {
		t.Errorf("aviso ao cliente enfileirado sem cliente: %d", n)
	}
}

// Cenário 29a: o agente nunca troca o cliente já ligado, e um nome só não é nome completo.
func TestLeitor_NaoTrocaClienteNemLigaPrimeiroNome(t *testing.T) {
	c := novoCenario(t, lido(t, comPartes("Carlos Pereira")), lido(t, comPartes("Carla")))
	c.ligarPapeis(t, PapelLeitor)
	maria := c.novoContato(t, "Maria Souza")
	c.novoContato(t, "Carlos Pereira")
	c.novoContato(t, "Carla")
	ligado, _ := c.novoProcesso(t, maria)
	semCliente, _ := c.novoProcesso(t, pgtype.UUID{})
	l := novoLeitor(c)
	if err := c.ler(t, l, c.novaMovimentacao(t, ligado, "Autor: Carlos Pereira.")); err != nil {
		t.Fatal(err)
	}
	if err := c.ler(t, l, c.novaMovimentacao(t, semCliente, "Autora: Carla.")); err != nil {
		t.Fatal(err)
	}
	if got, por := c.clienteDoProcesso(t, ligado); got != maria || por != "equipe" {
		t.Errorf("o agente trocou o cliente: %v por %q", got, por)
	}
	if got, _ := c.clienteDoProcesso(t, semCliente); got.Valid {
		t.Error("ligou pelo primeiro nome só")
	}
}

// Cenário 29a: o CPF do texto que bate com o de um contato liga sozinho e vence o nome; o CPF não vai ao banco puro.
func TestLeitor_LigaPeloCPF(t *testing.T) {
	c := novoCenario(t, lido(t, comPartes("Pedro Alves")))
	c.ligarPapeis(t, PapelLeitor)
	chave, err := contato.NovaChaveCPF(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	dono := c.novoContato(t, "Outro Nome")
	if _, err := contato.DefinirCPF(t.Context(), c.pool, chave, c.tenant, dono, "529.982.247-25"); err != nil {
		t.Fatal(err)
	}
	c.novoContato(t, "Pedro Alves")
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Autor: Pedro Alves, CPF 529.982.247-25. Despacho.")
	if err := c.ler(t, NewLeitor(c.pool, c.modelo, 0, chave), mov); err != nil {
		t.Fatal(err)
	}
	if got, por := c.clienteDoProcesso(t, proc); got != dono || por != "agente_cpf" {
		t.Errorf("cliente = %v por %q, quero o dono do CPF por agente_cpf", got, por)
	}
}

// Cenário 29a: nome que o modelo devolve e não está no texto não liga ninguém.
func TestLeitor_NomeForaDoTextoNaoLiga(t *testing.T) {
	c := novoCenario(t, lido(t, comPartes("Maria Souza")))
	c.ligarPapeis(t, PapelLeitor)
	c.novoContato(t, "Maria Souza")
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	if err := c.ler(t, novoLeitor(c), c.novaMovimentacao(t, proc, "Autor: João Lima. Despacho.")); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.clienteDoProcesso(t, proc); got.Valid {
		t.Error("ligou por um nome que não está no texto")
	}
}
