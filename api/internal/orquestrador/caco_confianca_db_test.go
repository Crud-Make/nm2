package orquestrador

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 113, itens 8 a 14: o que vale para todos passa pela direção, e a correção diz para onde foi.

// doEscritorioEDaPessoa conta as memórias que valem com o texto dado, por dono.
func (s memoriaPrivada) doEscritorioEDaPessoa(t *testing.T, texto string) [2]int {
	t.Helper()
	const sql = `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND texto = $2 AND esquecida_em IS NULL AND cliente_id IS NULL AND `
	return [2]int{s.contar(t, sql+"usuario_id IS NULL", s.e.tenant, texto), s.contar(t, sql+"usuario_id = $3", s.e.tenant, texto, s.e.usuario)}
}

func TestMemoriaDaDirecao_LembrarSoPelaDirecao(t *testing.T) {
	const direcao, equipe = true, false
	for _, c := range []struct {
		nome         string
		promover     bool
		ferramentas  []string
		fonte        string // que a busca antecipada devolveu, sem ferramenta no pedido
		doEscritorio bool
	}{
		{"direção", direcao, []string{}, "", true},
		{"atendente", equipe, []string{}, "", false},
		{"direção depois do que a equipe toda vê", direcao, []string{"ver_processo", "consultar_area"}, "", true},
		{"direção depois dos recebimentos", direcao, []string{"consultar_recebimentos"}, "", false},
		{"direção depois do consumo da IA", direcao, []string{"ler_consumo_da_ia"}, "", false},
		{"direção depois do atendimento", direcao, []string{"ver_conversa"}, "", false},
		{"direção com fonte aberta", direcao, []string{}, "Manual", true},
		// a fonte lida antes da fala prende: TestMemoriaSolta_FonteDeAreaPrende
		{"direção, com a fonte só dela na busca que respondeu a própria fala", direcao, []string{}, "Sócios.pdf", true},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t, iateste.Texto(lembrarNoEscritorio(comum)))
			if c.promover {
				s.promover(t)
			}
			s.scan(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por, restrita_direcao)
				VALUES ($1, 'Manual', 'faq', 'x', 'a', $2, false), ($1, 'Sócios.pdf', 'faq', 'y', 'b', $2, true) RETURNING id`, new(pgtype.UUID), s.e.tenant, s.e.usuario)
			if c.fonte != "" {
				s.scan(t, `INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, itens, fontes)
					VALUES ($1, $2, 'consultar_acervo', 'ok', 1, ARRAY[$3]) RETURNING id`, new(pgtype.UUID), s.e.tenant, s.e.usuario, c.fonte)
			}
			s.memorizar(t, c.ferramentas)
			quero := [2]int{0, 1}
			if c.doEscritorio {
				quero = [2]int{1, 0}
			}
			if got := s.doEscritorioEDaPessoa(t, comum); got != quero {
				t.Errorf("do escritório e da pessoa = %v, quero %v", got, quero)
			}
		})
	}
}

// A conversa de quem não é da direção não troca nem apaga a do escritório: a versão nova fica com a pessoa.
func TestMemoriaDaDirecao_ConversaDaEquipeNaoMudaADoEscritorio(t *testing.T) {
	for papel, muda := range map[string]bool{"atendente": false, "admin": true} {
		t.Run(papel, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			if muda {
				s.promover(t)
			}
			trocada, apagada := s.guardar(t, pgtype.UUID{}, comum), s.guardar(t, pgtype.UUID{}, "Café às 16h")
			s.n.modelo = iateste.Novo(iateste.Texto(fmt.Sprintf(`{"operacoes":[{"acao":"atualizar","id":%q,"tipo":"fato","texto":"Fecha às 19h"},
				{"acao":"esquecer","id":%q}]}`, trocada.String(), apagada.String())))
			s.memorizar(t, []string{})
			quero := [3][2]int{{1, 0}, {1, 0}, {0, 1}}
			if muda {
				quero = [3][2]int{{0, 0}, {0, 0}, {1, 0}}
			}
			got := [3][2]int{s.doEscritorioEDaPessoa(t, comum), s.doEscritorioEDaPessoa(t, "Café às 16h"), s.doEscritorioEDaPessoa(t, "Fecha às 19h")}
			if got != quero {
				t.Errorf("trocada, apagada e nova (escritório, pessoa) = %v, quero %v", got, quero)
			}
		})
	}
}

func TestMemoriaDaDirecao_TelaDizQuemPodeEditar(t *testing.T) {
	s := novaMemoriaPrivada(t)
	atendente, admin := s.leitores["fora"], s.leitores["admin"]
	doEscritorio := s.guardar(t, pgtype.UUID{}, comum)
	minha := s.guardar(t, atendente.UsuarioID, pessoal)
	doCliente := s.guardarDoCliente(t, s.e.tenant, s.cliente(t, s.e.tenant, "Maria Souza"), "Acordo em 3 vezes")
	podeEditar := func(q sessao.Identidade) map[string]bool {
		_, corpo := s.pedir(t, s.memoria().listarMemoriasHTTP, q, doEscritorio, "")
		var r struct{ Itens []CacoMemoria }
		if err := json.Unmarshal([]byte(corpo), &r); err != nil || !strings.Contains(corpo, `"podeEditar":`) {
			t.Fatalf("lista = %s (%v)", corpo, err)
		}
		m := map[string]bool{}
		for _, i := range r.Itens {
			m[i.Texto] = i.PodeEditar
		}
		return m
	}
	if m := podeEditar(atendente); m[comum] || !m[pessoal] || !m["Acordo em 3 vezes"] {
		t.Errorf("atendente pode editar = %v", m)
	}
	if !podeEditar(admin)[comum] {
		t.Error("a direção não pode editar a do escritório")
	}
	for _, h := range []http.HandlerFunc{s.memoria().editarMemoriaHTTP, s.memoria().esquecerMemoriaHTTP} {
		if st, corpo := s.pedir(t, h, atendente, doEscritorio, `{"texto":"Fecha às 19h"}`); st != http.StatusForbidden || !strings.Contains(corpo, tituloSoADirecao) {
			t.Errorf("atendente na do escritório = %d %s", st, corpo)
		}
	}
	if got := s.texto(t, doEscritorio); got != comum {
		t.Errorf("a do escritório ficou %q", got)
	}
	for nome, id := range map[string]pgtype.UUID{"a própria": minha, "a do cliente": doCliente} {
		if st, corpo := s.pedir(t, s.memoria().editarMemoriaHTTP, atendente, id, `{"texto":"Trocada"}`); st != http.StatusOK || !strings.Contains(corpo, `"podeEditar":true`) {
			t.Errorf("%s: editar = %d %s", nome, st, corpo)
		}
		if st, corpo := s.pedir(t, s.memoria().esquecerMemoriaHTTP, atendente, id, ""); st != http.StatusNoContent {
			t.Errorf("%s: apagar = %d %s", nome, st, corpo)
		}
	}
	if st, corpo := s.pedir(t, s.memoria().editarMemoriaHTTP, admin, doEscritorio, `{"texto":"Fecha às 19h"}`); st != http.StatusOK || !strings.Contains(corpo, `"podeEditar":true`) {
		t.Errorf("direção: editar = %d %s", st, corpo)
	}
	if st, _ := s.pedir(t, s.memoria().esquecerMemoriaHTTP, admin, doEscritorio, ""); st != http.StatusNoContent {
		t.Errorf("direção: apagar = %d", st)
	}
}

// O destino é o que ficou gravado: na base, na fila, no cliente ou só com a pessoa.
func TestAvaliacao_DestinoDaCorrecao(t *testing.T) {
	const prazo, processo = "O prazo interno é de 5 dias", "No 0001234-55.2026.8.05.0001 são 5 dias"
	for _, c := range []struct {
		papel       sessao.Papel
		certa       string
		ferramentas []string
		quero       string
	}{
		{sessao.Atendente, prazo, []string{"consultar_acervo"}, "proposta"},
		{sessao.Gestor, prazo, []string{"listar_tarefas_da_lista"}, "proposta"},
		{sessao.Atendente, "Veja " + tituloPrivado, []string{}, "pessoa"},
		{sessao.Atendente, processo, []string{}, "pessoa"},
		{sessao.Atendente, "Para Otávio Prado são 5 dias", []string{}, "pessoa"},
		{sessao.Atendente, "Para Maria Souza são 5 dias", []string{}, "cliente"},
		{sessao.Atendente, "", []string{}, ""},
		{sessao.Admin, prazo, []string{"consultar_acervo"}, "escritorio"},
		{sessao.Admin, prazo, []string{"ver_operacao", "ler_documento"}, "escritorio"},
		{sessao.Admin, "Veja " + tituloPrivado, []string{}, "pessoa"},
		{sessao.Admin, processo, []string{}, "pessoa"},
		{sessao.Admin, "Para Otávio Prado são 5 dias", []string{}, "pessoa"},
		{sessao.Admin, "Para Maria Souza são 5 dias", []string{}, "cliente"},
		{sessao.Admin, "", []string{}, ""},
	} {
		t.Run(fmt.Sprintf("%s %v %s", c.papel, c.ferramentas, c.certa), func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			s.cliente(t, s.e.tenant, "Maria Souza")
			s.cliente(t, s.e.tenant, "Otávio Prado")
			s.cliente(t, s.e.tenant, "Otávio Prado")
			quem := s.direcao
			quem.Papel = c.papel
			av, err := s.av.AvaliarResposta(t.Context(), quem, s.respostaDoCaco(t, s.e, c.ferramentas), -1, "errado", c.certa)
			if err != nil || av.Destino != c.quero {
				t.Fatalf("destino = %q (%v), quero %q", av.Destino, err, c.quero)
			}
			memoria := func(dono string) int {
				return s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND tipo = 'correcao' AND `+dono, s.e.tenant)
			}
			got := map[string]int{"escritorio": memoria("usuario_id IS NULL AND cliente_id IS NULL"), "cliente": memoria("cliente_id IS NOT NULL"),
				"pessoa": memoria("usuario_id IS NOT NULL"), "proposta": s.noEstado(t, "proposta", c.certa), "aprovada": s.noEstado(t, "aprovada", c.certa)}
			quero := map[string]int{"escritorio": 0, "cliente": 0, "pessoa": 0, "proposta": 0, "aprovada": 0}
			switch c.quero {
			case "escritorio":
				quero["escritorio"], quero["aprovada"] = 1, 1
			case "cliente":
				quero["cliente"] = 1
			case "proposta":
				quero["proposta"], quero["pessoa"] = 1, 1
			default:
				quero["pessoa"] = 1
			}
			if fmt.Sprint(got) != fmt.Sprint(quero) {
				t.Errorf("gravado = %v, quero %v", got, quero)
			}
		})
	}
}

// O que o Caco respondeu não vai para quem não podia ver o que ele leu: nem na fila, nem na memória do escritório.
func TestAvaliacao_SemORespondidoDepoisDeLerRestrito(t *testing.T) {
	const certa, disse = "O prazo interno é de 5 dias", "Você recebeu"
	for _, c := range []struct {
		papel      sessao.Papel
		ferramenta string
		leva       bool
	}{
		{sessao.Atendente, "ver_processo", true},
		{sessao.Atendente, "listar_tarefas_da_lista", false},
		{sessao.Admin, "ver_processo", true},
		{sessao.Admin, "listar_tarefas_da_lista", false},
		{sessao.Admin, "consultar_recebimentos", false},
	} {
		t.Run(string(c.papel)+" "+c.ferramenta, func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			quem := s.direcao
			quem.Papel = c.papel
			s.avaliar(t, quem, s.respostaDoCaco(t, s.e, []string{c.ferramenta}), -1, certa)
			sql := `SELECT resposta_dada FROM conhecimentos_propostos WHERE tenant_id = $1`
			if c.papel == sessao.Admin {
				sql = `SELECT texto FROM caco_memorias WHERE tenant_id = $1 AND usuario_id IS NULL`
			}
			var texto string
			s.scan(t, sql, &texto, s.e.tenant)
			if strings.Contains(texto, disse) != c.leva || c.papel == sessao.Admin && !strings.Contains(texto, certa) {
				t.Errorf("gravado = %q, quero com o que o Caco disse = %v", texto, c.leva)
			}
		})
	}
}

// A direção é avisada uma vez: a mesma correção reenviada, ou de outra resposta, não repete o recado, e o texto dela não vai.
func TestAvaliacao_PropostaNovaAvisaADirecaoUmaVez(t *testing.T) {
	s := novaAvaliacaoNaBase(t)
	const certa = "O prazo interno é de 5 dias"
	atendente := quem(s.e.tenant, s.e.usuario)
	recados := func(q sessao.Identidade) int {
		return s.contar(t, `SELECT count(*) FROM chat_mensagens m JOIN chat_participantes p ON p.tenant_id = m.tenant_id AND p.conversa_id = m.conversa_id
			WHERE m.tenant_id = $1 AND p.usuario_id = $2 AND m.do_agente AND m.texto LIKE 'Sugeriram uma resposta nova%quanto recebi?%'`, s.e.tenant, q.UsuarioID)
	}
	msg := s.respostaDoCaco(t, s.e, []string{})
	s.falha = fmt.Errorf("base fora do ar")
	if _, err := s.av.AvaliarResposta(t.Context(), atendente, msg, -1, "", certa); err == nil || recados(s.leitores["admin"]) != 0 {
		t.Fatalf("recado antes do commit (%v)", err)
	}
	s.falha = nil
	s.avaliar(t, atendente, msg, -1, certa)
	s.avaliar(t, atendente, msg, -1, certa)
	s.avaliar(t, atendente, s.outraResposta(t), -1, certa)
	if n := recados(s.leitores["admin"]); n != 1 {
		t.Errorf("recados à direção = %d, quero 1", n)
	}
	for _, nome := range []string{"gestor", "fora"} {
		if n := recados(s.leitores[nome]); n != 0 {
			t.Errorf("recados a %s = %d", nome, n)
		}
	}
	if n := s.contar(t, `SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND texto LIKE '%' || $2 || '%'`, s.e.tenant, certa); n != 0 {
		t.Errorf("o recado levou o texto da correção: %d", n)
	}
	s.avaliar(t, atendente, msg, -1, "São 6 dias")
	if n := recados(s.leitores["admin"]); n != 2 {
		t.Errorf("outra proposta: recados = %d, quero 2", n)
	}
}

// Com a pasta do cliente aberta, a correção é dele mesmo sem citar o nome: depois de ler tarefa ela fica só com a pessoa.
func TestAvaliacao_PastaDeClienteNaoViraProposta(t *testing.T) {
	const certa = "O prazo combinado é de 5 dias"
	for _, papel := range []sessao.Papel{sessao.Atendente, sessao.Admin} {
		s := novaAvaliacaoNaBase(t)
		msg := s.respostaDoCaco(t, s.e, []string{"listar_tarefas_da_lista"})
		s.scan(t, `UPDATE pedidos_agente_interno SET cliente_id = $2 WHERE mensagem_id = $1 RETURNING id`, new(pgtype.UUID), s.e.mensagem, s.cliente(t, s.e.tenant, "Maria Souza"))
		quem := s.direcao
		quem.Papel = papel
		av, err := s.av.AvaliarResposta(t.Context(), quem, msg, -1, "", certa)
		if n := s.noEstado(t, "proposta", certa) + s.noEstado(t, "aprovada", certa); err != nil || av.Destino != "pessoa" || n != 0 {
			t.Errorf("%s: destino = %q, na base ou na fila = %d (%v)", papel, av.Destino, n, err)
		}
	}
}
