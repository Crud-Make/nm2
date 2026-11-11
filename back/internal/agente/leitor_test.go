package agente

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

const textoComPrazo = "Intimação: fica a parte autora intimada a se manifestar no prazo de 15 (quinze) dias."

// Cenários 24, 25, 27 e 30: o Leitor grava tipo, resumos e o prazo escrito; o aviso nasce na mesma transação.
func TestLeitor_GravaLeituraPrazoEAviso(t *testing.T) {
	v := leituraOK("intimacao")
	v["prazo"] = map[string]any{"dias": 15, "corrido": false}
	c := novoCenario(t, lido(t, v))
	c.ligarPapeis(t, PapelLeitor)
	proc, _ := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
	mov := c.novaMovimentacao(t, proc, textoComPrazo)
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	l, ok := c.leitura(t, mov)
	if !ok || l.situacao != processo.LeituraLida || l.tipo != "intimacao" || l.custo != 2 {
		t.Fatalf("leitura = %+v %v", l, ok)
	}
	if quero := processo.DataLimite(diaDeTeste, 15, false); l.prazoDias != 15 || !l.dataLimite.Equal(quero) {
		t.Errorf("prazo = %d até %s, quero 15 até %s", l.prazoDias, l.dataLimite, quero)
	}
	if n := c.jobsDaMovimentacao(t, "movimentacao.avisar", mov); n != 1 {
		t.Errorf("jobs do aviso = %d, quero 1", n)
	}
	p := c.modelo.Pedidos()[0]
	if p.Modelo != ia.ModeloRapido || len(p.Ferramentas) != 0 || !strings.Contains(p.Mensagens[0].Texto, "15 (quinze) dias") {
		t.Errorf("pedido = modelo %s, %d ferramentas", p.Modelo, len(p.Ferramentas))
	}
	if g := gastoDoMes(t, c.pool, c.tenant); g != 2 {
		t.Errorf("gasto do mês = %v, quero 2 (spec 023)", g)
	}
}

// Cenário 37 e spec 027, cenário 5: desligado, o Leitor não chama o modelo nem grava; a movimentação fica pendente.
func TestLeitor_DesligadoNaoLe(t *testing.T) {
	c := novoCenario(t)
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, textoComPrazo)
	if err := c.ler(t, novoLeitor(c), mov); !errors.As(err, new(*rivertype.JobSnoozeError)) {
		t.Fatalf("erro = %v, quero soneca", err)
	}
	if _, ok := c.leitura(t, mov); ok || len(c.modelo.Pedidos()) != 0 {
		t.Errorf("leu com o papel desligado: %d chamadas", len(c.modelo.Pedidos()))
	}
}

// Cenário 25: prazo que o texto não diz é descartado; a leitura fica.
func TestLeitor_PrazoInventadoNaoEntra(t *testing.T) {
	v := leituraOK("despacho")
	v["prazo"] = map[string]any{"dias": 10, "corrido": true}
	c := novoCenario(t, lido(t, v))
	c.ligarPapeis(t, PapelLeitor)
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Vista às partes. Conclusos.")
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	if l, ok := c.leitura(t, mov); !ok || l.situacao != processo.LeituraLida || l.prazoDias != 0 {
		t.Errorf("leitura = %+v, quero lida sem prazo", l)
	}
}

// Cenário 26: tipo fora da lista ou JSON que não vem fica "a conferir", com aviso e sem nada ao cliente.
func TestLeitor_NaoEntendeuFicaAConferir(t *testing.T) {
	foraDaLista := leituraOK("embargos")
	casos := map[string][]iateste.Passo{
		"tipo fora da lista": {lido(t, foraDaLista)},
		"json inválido":      {iateste.Texto("não sei"), iateste.Texto("também não")},
	}
	for nome, roteiro := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCenario(t, roteiro...)
			c.ligarPapeis(t, PapelLeitor)
			proc, numero := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
			mov := c.novaMovimentacao(t, proc, "texto truncado ###")
			if err := c.ler(t, novoLeitor(c), mov); err != nil {
				t.Fatal(err)
			}
			if l, ok := c.leitura(t, mov); !ok || l.situacao != processo.LeituraAConferir || l.tipo != "" {
				t.Errorf("leitura = %+v %v, quero a conferir", l, ok)
			}
			avisos := c.avisosDoTipo(t, "movimentacao_a_conferir")
			if len(avisos) != 1 || !strings.Contains(avisos[0], processo.NumeroFinal(numero)) {
				t.Errorf("avisos = %q", avisos)
			}
			if n := c.jobsDaMovimentacao(t, "movimentacao.avisar", mov); n != 0 {
				t.Errorf("a conferir enfileirou %d avisos ao cliente", n)
			}
		})
	}
}

// Cenário 26: aviso de sistema (senha, manutenção) não é movimentação e não grava leitura.
func TestLeitor_AvisoDeSistemaDescartado(t *testing.T) {
	c := novoCenario(t, lido(t, map[string]any{"descartar": true}))
	c.ligarPapeis(t, PapelLeitor)
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Sua senha do sistema expira amanhã.")
	if err := c.ler(t, novoLeitor(c), mov); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.leitura(t, mov); ok {
		t.Error("gravou leitura de aviso de sistema")
	}
}

// Cenários 28 e 29: o job repetido e a leitura da equipe não chamam o modelo nem mudam o que está gravado.
func TestLeitor_RepetirEEdicaoDaEquipe(t *testing.T) {
	c := novoCenario(t, lido(t, leituraOK("juntada")))
	c.ligarPapeis(t, PapelLeitor)
	proc, _ := c.novoProcesso(t, pgtype.UUID{})
	mov := c.novaMovimentacao(t, proc, "Juntada de petição.")
	l := novoLeitor(c)
	for range 2 {
		if err := c.ler(t, l, mov); err != nil {
			t.Fatal(err)
		}
	}
	daEquipe := c.novaMovimentacao(t, proc, "Despacho.")
	usuario := novoUsuario(t, c.pool, c.tenant, "Advogada")
	c.exec(t, `INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente,
		editada_por) VALUES ($1, $2, 'lida', 'despacho', 'da equipe', 'da equipe', $3)`, c.tenant, daEquipe, usuario)
	if err := c.ler(t, l, daEquipe); err != nil {
		t.Fatal(err)
	}
	if n := len(c.modelo.Pedidos()); n != 1 {
		t.Errorf("chamadas ao modelo = %d, quero 1", n)
	}
	if g, _ := c.leitura(t, daEquipe); g.resumoCliente != "da equipe" {
		t.Errorf("a leitura da equipe virou %q", g.resumoCliente)
	}
}

// Cenário 23: o job com o escritório B não lê a movimentação do A.
func TestLeitor_OutroEscritorioNaoLe(t *testing.T) {
	a, b := novoCenario(t), novoCenario(t, lido(t, leituraOK("despacho")))
	a.ligarPapeis(t, PapelLeitor)
	b.ligarPapeis(t, PapelLeitor)
	proc, _ := a.novoProcesso(t, pgtype.UUID{})
	mov := a.novaMovimentacao(t, proc, "Despacho.")
	err := b.ler(t, novoLeitor(b), mov)
	if !errors.As(err, new(*rivertype.JobCancelError)) || !errors.Is(err, processo.ErrNaoEncontrada) {
		t.Errorf("erro = %v, quero cancelar com não encontrada", err)
	}
	if _, ok := a.leitura(t, mov); ok || len(b.modelo.Pedidos()) != 0 {
		t.Error("o B leu a movimentação do A")
	}
}

// Cenários 30 e 6: segredo de justiça e arquivado ficam lidos, sem aviso ao cliente.
func TestLeitor_SegredoEArquivadoNaoAvisam(t *testing.T) {
	for nome, ajuste := range map[string]string{
		"segredo":   `UPDATE processos SET segredo_justica = true WHERE id = $1`,
		"arquivado": `UPDATE processos SET situacao = 'arquivado' WHERE id = $1`,
	} {
		t.Run(nome, func(t *testing.T) {
			c := novoCenario(t, lido(t, leituraOK("despacho")))
			c.ligarPapeis(t, PapelLeitor)
			proc, _ := c.novoProcesso(t, c.novoContato(t, "Maria Souza"))
			c.exec(t, ajuste, proc)
			mov := c.novaMovimentacao(t, proc, "Despacho.")
			if err := c.ler(t, novoLeitor(c), mov); err != nil {
				t.Fatal(err)
			}
			if _, ok := c.leitura(t, mov); !ok || c.jobsDaMovimentacao(t, "movimentacao.avisar", mov) != 0 {
				t.Errorf("leitura gravada %v; quero lida e sem aviso", ok)
			}
		})
	}
}
