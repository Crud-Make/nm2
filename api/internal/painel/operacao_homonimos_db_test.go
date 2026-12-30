package painel

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 116, item 33: o nome que serve a mais de um cliente do resultado é dito, com o que separa um do outro, e o item de nome igual diz de qual é;
// número de processo, título de tarefa e nome de um cliente só não disparam o aviso.
func TestOperacao_Homonimos(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	cliente := func(nome, cpf string, advogado any, arquivada bool) pgtype.UUID {
		p := m.pasta(t, m.a, nome, advogado, nil, arquivada)
		m.mudar(t, `UPDATE clientes SET cpf_cnpj = nullif($2, '') WHERE id = $1`, p, cpf)
		m.pendenciaDe(t, m.a, p, "documento", "Juntar comprovante", 3, false)
		m.tarefaAberta(t, m.a, "Pedir laudo", beto, p, nil, "pendente")
		return p
	}
	uma, outra := cliente("Maria Silva", "529.982.247-25", ana, false), cliente("Maria da Silva", "", beto, false)
	igual := cliente("MARIA SILVA", "11144477735", m.inativo, false) // o advogado que saiu do escritório não é dito
	antiga := cliente("Maria Silva Prado", "", ana, true)
	cliente("Osvaldo Pires", "", ana, false)
	link := func(p pgtype.UUID) string { return "/controladoria/" + p.String() }
	da := map[string]string{"uma": "Maria Silva (CPF ou CNPJ de final 4725, advogado Ana, " + link(uma) + ")", "outra": "Maria da Silva (advogado Beto, " + link(outra) + ")",
		"igual": "MARIA SILVA (CPF ou CNPJ de final 7735, " + link(igual) + ")", "antiga": "Maria Silva Prado (arquivada, " + link(antiga) + ")"}
	for _, c := range []struct {
		assunto, termo, quantos string
		quais                   []string
	}{
		{OperacaoResponsavel, "maria silva", "4 clientes", []string{"uma", "outra", "igual", "antiga"}},
		{OperacaoCarteira, "Maria da Silva", "4 clientes", []string{"uma", "outra", "igual", "antiga"}},
		{OperacaoPendencias, "Maria Silva", "3 clientes", []string{"uma", "outra", "igual"}},
		{OperacaoPendencias, "Dona Maria Prado", "", nil},
		{OperacaoPendencias, "Osvaldo", "", nil},
		{OperacaoPendencias, "comprovante", "", nil},
		{OperacaoCarteira, "laudo", "", nil},
	} {
		v := m.ver(t, "admin", c.assunto, "", c.termo)
		if tem := strings.Contains(v.Visao, "clientes têm esse nome"); tem != (c.quantos != "") || !strings.Contains(v.Visao, c.quantos) {
			t.Errorf("%s/%s: visão = %q, quer %q", c.assunto, c.termo, v.Visao, c.quantos)
		}
		for quem, texto := range da {
			if strings.Contains(v.Visao, texto) != slices.Contains(c.quais, quem) {
				t.Errorf("%s/%s: %q na visão %q, quer %v", c.assunto, c.termo, texto, v.Visao, c.quais)
			}
		}
	}
	var clientes []string
	for _, it := range m.ver(t, "admin", OperacaoCarteira, "", "Maria Silva").parte(t, "tarefas abertas").Itens {
		clientes = append(clientes, it.Cliente)
	}
	slices.Sort(clientes)
	quer := []string{"MARIA SILVA (" + link(igual) + ")", "Maria Silva (" + link(uma) + ")", "Maria Silva Prado", "Maria da Silva"}
	if slices.Sort(quer); !slices.Equal(clientes, quer) {
		t.Errorf("clientes das tarefas = %q, quer %q", clientes, quer)
	}
}

// O nome comum diz os primeiros e quantos faltam; do cliente travado, quem não é da administração só recebe o nome e o link.
func TestOperacao_HomonimosDemais(t *testing.T) {
	m := novaMesaOperacao(t)
	ana := m.sessoes["ana"].UsuarioID
	var travada pgtype.UUID
	for i := range 7 {
		p := m.pasta(t, m.a, fmt.Sprintf("Joana %c", 'A'+i), ana, nil, false)
		m.mudar(t, `UPDATE clientes SET cpf_cnpj = $2 WHERE id = $1`, p, fmt.Sprintf("1114447773%d", i))
		if i == 0 {
			travada = p
			m.mudar(t, `UPDATE clientes SET processamento_autorizado = false WHERE id = $1`, p)
		}
	}
	so := "Joana A (/controladoria/" + travada.String() + ")"
	for quem, quer := range map[string]bool{"admin": false, "beto": true} {
		v := m.ver(t, quem, OperacaoResponsavel, "", "Joana")
		if !strings.Contains(v.Visao, "7 clientes têm esse nome") || !strings.Contains(v.Visao, "e mais 2") || strings.Contains(v.Visao, "Joana F") {
			t.Errorf("%s: %q", quem, v.Visao)
		}
		if strings.Contains(v.Visao, so) != quer || strings.Contains(v.Visao, "7730") == quer {
			t.Errorf("%s, cliente travado: %q", quem, v.Visao)
		}
	}
}
