package dossie

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// comMuito põe na pasta da Maria mais do que cabe numa página em cada lista e, no feito, as quatro fontes com horas iguais.
func (c *cenario) comMuito(t *testing.T) {
	t.Helper()
	c.comHistorico(t)
	for _, sql := range []string{
		`INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em) SELECT $1, t.id, t.responsavel_id, 'Comentário ' || n, '2026-03-01T15:00:00Z'
			FROM tarefas t, generate_series(1, 40) n WHERE t.tenant_id = $1 AND t.descricao = 'Protocolar o benefício'`,
		`INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao, resolvida_em, resolvida_por) SELECT tenant_id, id, 'outro', 'Pendência ' || n,
			CASE WHEN n > 23 THEN '2026-03-01T15:00:00Z'::timestamptz END, CASE WHEN n > 23 THEN advogado_id END FROM clientes, generate_series(1, 58) n WHERE tenant_id = $1`,
		`INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por) SELECT p.tenant_id, p.id, 'manual',
			'2026-03-01T15:00:00Z'::timestamptz + (n % 3) * interval '1 day', '2026-03-01', 'Andamento ' || n, u.id
			FROM processos p, usuarios u, generate_series(1, 35) n WHERE p.tenant_id = $1 AND u.tenant_id = $1`,
		`INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite) SELECT tenant_id, id, 15, false, '2026-04-01'::date + substring(texto FROM '[0-9]+')::int FROM movimentacoes
			WHERE tenant_id = $1 AND texto LIKE 'Andamento %' ORDER BY id LIMIT 23`,
		`INSERT INTO audiencias (tenant_id, cliente_id, tipo, titulo, data_hora, status, criado_por) SELECT c.tenant_id, c.id, 'una', 'Audiência ' || n,
			CASE WHEN n > 23 THEN '2026-03-01T15:00:00Z' ELSE now() + interval '5 days' END, CASE WHEN n > 23 THEN 'realizada' ELSE 'agendada' END, c.advogado_id
			FROM clientes c, generate_series(1, 46) n WHERE c.tenant_id = $1`,
		`INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) SELECT tenant_id, lpad(n::text, 20, '0'), contato_id, 'equipe'
			FROM clientes_contatos, generate_series(1, 23) n WHERE tenant_id = $1`,
		`INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem) SELECT tenant_id, id, 'BPC', 'Documento ' || n, 1 FROM clientes, generate_series(1, 23) n WHERE tenant_id = $1`,
		`INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, criada_em) SELECT tenant_id, id, 'Tarefa ' || n, 'pessoa', '2026-02-10T13:00:00Z' FROM clientes, generate_series(1, 23) n WHERE tenant_id = $1`,
		`INSERT INTO tarefas (tenant_id, descricao, origem, criada_em) SELECT $1, 'Maria Souza ' || n, 'pessoa', '2026-02-10T13:00:00Z' FROM generate_series(1, 23) n`,
	} {
		c.gravar(t, sql)
	}
	var itens []string
	for n := range 23 {
		itens = append(itens, "Item "+string(rune('a'+n)))
	}
	c.checklist(t, "Protocolar o benefício", "Documentos", itens...)
}

type folhaLida struct {
	Total, ForaDaLista, ContinuaEm int
	Itens                          []json.RawMessage
}

// campos devolve o que o modelo recebe, por campo do JSON.
func campos(t *testing.T, h Historico) map[string]json.RawMessage {
	t.Helper()
	b, err := json.Marshal(h)
	m := map[string]json.RawMessage{}
	if err = errors.Join(err, json.Unmarshal(b, &m)); err != nil {
		t.Fatal(err)
	}
	return m
}

// Spec 116, item 35: com parte e aPartirDe, cada lista vai até o fim sem repetir nem pular, no chat e na voz, e a página traz só ela e a
// ficha da pasta.
func TestLer_ContinuaAteOFim(t *testing.T) {
	c := escritorio(t)
	c.comMuito(t)
	for canal, formato := range map[string]func(Historico) Historico{"chat": func(h Historico) Historico { return h }, "voz": Historico.ParaVoz} {
		inteiro := campos(t, formato(c.ler(t, c.admin, "Maria Souza")))
		for _, parte := range nomesDasPartes {
			var comeco folhaLida
			if err := json.Unmarshal(inteiro[parte], &comeco); err != nil || comeco.ContinuaEm != len(comeco.Itens)+1 || comeco.Total <= tetoDaLista {
				t.Fatalf("%s, %s: começo %d de %d, continua em %d, %v", canal, parte, len(comeco.Itens), comeco.Total, comeco.ContinuaEm, err)
			}
			vistos := map[string]bool{}
			for _, i := range comeco.Itens {
				vistos[string(i)] = true
			}
			for posicao := comeco.ContinuaEm; posicao > 0; {
				m := campos(t, formato(c.pagina(t, c.admin, acervo.PedidoDoHistorico{Cliente: "Maria Souza", Parte: parte, APartirDe: posicao})))
				var f folhaLida
				if err := json.Unmarshal(m[parte], &f); err != nil || len(m) != 2 || m["pasta"] == nil || f.Total != comeco.Total || len(f.Itens) == 0 ||
					f.ForaDaLista != f.Total-posicao+1-len(f.Itens) {
					t.Fatalf("%s, %s a partir de %d: %v, %d campos, %+v", canal, parte, posicao, err, len(m), f)
				}
				for _, i := range f.Itens {
					if vistos[string(i)] {
						t.Errorf("%s, %s a partir de %d repetiu %s", canal, parte, posicao, i)
					}
					vistos[string(i)] = true
				}
				posicao = f.ContinuaEm
			}
			if len(vistos) != comeco.Total {
				t.Errorf("%s, %s: saíram %d de %d", canal, parte, len(vistos), comeco.Total)
			}
		}
	}
}

func TestLer_PaginaQueNaoDa(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	for _, caso := range []struct {
		p    acervo.PedidoDoHistorico
		quer string
	}{
		{acervo.PedidoDoHistorico{Parte: "feito", APartirDe: -1}, "a partir de 1"},
		{acervo.PedidoDoHistorico{APartirDe: 31}, "mande também parte, que é uma destas: tarefasAbertas, "},
		{acervo.PedidoDoHistorico{Parte: "financeiro"}, "não tem essa parte; parte é uma destas: tarefasAbertas, "},
	} {
		caso.p.Cliente = "Maria Souza"
		var recusa acervo.RecusaDoHistorico
		if h, err := Ler(t.Context(), c.pool, c.admin, caso.p); !errors.As(err, &recusa) || !strings.Contains(recusa.Error(), caso.quer) || h.Pasta != nil {
			t.Errorf("%+v: %v", caso.p, err)
		}
	}
	for nome, parte := range map[string]string{"Tarefas abertas": "tarefasAbertas", "PENDÊNCIAS": "pendencias", "tarefasSemPasta": "tarefasSemPasta"} {
		if m := campos(t, c.pagina(t, c.admin, acervo.PedidoDoHistorico{Cliente: "Maria Souza", Parte: nome})); len(m) != 2 || m[parte] == nil {
			t.Errorf("%q trouxe %v", nome, m)
		}
	}
	h := c.pagina(t, c.admin, acervo.PedidoDoHistorico{Cliente: "Maria Souza", Parte: "feito", APartirDe: 1 << 62})
	if h.Feito.Total != 6 || len(h.Feito.Itens) != 0 || h.Feito.ForaDaLista != 0 || h.Feito.ContinuaEm != 0 {
		t.Errorf("depois do fim: %+v", h.Feito)
	}
}

// O travado, os homônimos e a tarefa de espaço privado valem na página como no histórico inteiro.
func TestLer_PaginaComAMesmaVisao(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, lista_id, status, concluida_em, concluida_por)
		VALUES ($1, $2, 'Acordo sigiloso', 'pessoa', $3, 'concluida', now(), $4)`, c.maria, c.lista(t, true), c.ana)
	atendente := importadateste.Atendente(t, c.pool, c.tenant)
	pedido := acervo.PedidoDoHistorico{Cliente: "Maria Souza", Parte: "feito"}
	for papel, quer := range map[*sessao.Identidade]int{&c.admin: 7, &atendente: 6} {
		if h := c.pagina(t, *papel, pedido); h.Feito.Total != quer || strings.Contains(strings.Join(oQueFoiFeito(h), "\n"), "sigiloso") != (quer == 7) {
			t.Errorf("%s: feito %d, quer %d", papel.Papel, h.Feito.Total, quer)
		}
	}
	pedido.APartirDe = 4
	c.gravar(t, `UPDATE clientes SET processamento_autorizado = false WHERE tenant_id = $1`)
	travado := c.pagina(t, atendente, pedido)
	if m := campos(t, travado); len(m) != 1 || travado.Pasta.Restrito == "" {
		t.Errorf("travado: %v", m)
	}
	c.conferirAlvo(t, travado, c.maria.String())
	c.gravar(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza')`)
	if h := c.pagina(t, atendente, pedido); len(h.Candidatos) != 2 || h.Feito != nil {
		t.Errorf("homônimos: %+v", h)
	}
}

// Sem uma das fontes, a posição não valeria na leitura seguinte: o começo sai sem dizer de onde continua e a página não sai.
func TestRodar_FeitoIncompletoNaoContinua(t *testing.T) {
	for _, antes := range []int{0, 30} {
		l := leitor{agora: time.Now(), h: Historico{pagina: pagina{parteFeito, antes}}}
		l.rodar(t.Context(), []parte{
			{"prazos", "", func(context.Context) error { t.Error("leu os prazos"); return nil }},
			{"proximasAudiencias", "audiências", func(context.Context) error { return errors.New("banco fora") }},
			{"", "andamentos", func(context.Context) error { l.fontes[dosProcessos] = fonte{make([]fato, 60), 80}; return nil }},
		})
		if len(l.h.NaoLido) != 1 || l.h.NaoLido[0] != "feito (audiências)" {
			t.Errorf("depois de %d, não leu %v", antes, l.h.NaoLido)
		}
		if f := l.h.ParaVoz().Feito; (f == nil) != (antes > 0) || f != nil && (f.ForaDaLista != 77 || f.ContinuaEm != 0) {
			t.Errorf("depois de %d: %+v", antes, f)
		}
	}
}

// Pedida sozinha na voz, a lista de textos longos sai com menos itens, nunca com nenhum.
func TestParaVoz_ParteSozinhaSempreAnda(t *testing.T) {
	longo := strings.Repeat("x", textoMaximo)
	itens := []ItemAberto{{longo, longo, longo, longo, "Ana", ""}, {longo, longo, longo, longo, "Ana", ""}, {longo, longo, longo, longo, "Ana", ""}}
	pg := pagina{"itensDeChecklistAbertos", 0}
	h := Historico{pagina: pg, ItensDeChecklist: folha(pg, itens, 9, tetoDaLista)}.ParaVoz()
	if l := h.ItensDeChecklist; len(l.Itens) != 2 || l.ContinuaEm != 3 || l.ForaDaLista != 7 || !h.cabeNaVoz() {
		t.Errorf("na voz: %d itens, continua em %d", len(l.Itens), l.ContinuaEm)
	}
}
