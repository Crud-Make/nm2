package orquestrador

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 115, parte A, contra o Postgres com o modelo falso: prova o encanamento, não a escolha do modelo.

const passageiro = "Em 29/12 atende na sala dos fundos"

// pedeParaLembrar é o modelo escrevendo na ferramenta um texto que ela não aceita mais.
func pedeParaLembrar(texto, resto string) ia.Chamada {
	return chama(equipe.Lembrar.Nome, `{"tipo":"fato","texto":"`+texto+`"`+resto+`}`)
}

// leuDasFalas é o que a leitura das falas da pessoa devolve depois da chamada da ferramenta.
func leuDasFalas(acao, texto, resto string) iateste.Passo {
	return iateste.Texto(`{"operacoes":[{"acao":"` + acao + `","tipo":"fato","texto":"` + texto + `"` + resto + `}]}`)
}

// lembrando é o pedido atendido: o modelo chama a ferramenta com outro texto, e vale o que se leu das falas.
func lembrando(texto, resto string) []iateste.Passo {
	return []iateste.Passo{iateste.Chamadas(pedeParaLembrar("o texto do modelo não vale", "")), leuDasFalas("lembrar", texto, resto)}
}

// pedirParaLembrar manda uma fala nova na conversa e devolve o que a ferramenta disse ao modelo.
func (s *memoriaPrivada) pedirParaLembrar(t *testing.T, dominio string, passos ...iateste.Passo) ia.Resultado {
	t.Helper()
	return s.pedirDizendo(t, dominio, "lembra disso", passos...)
}

func (s *memoriaPrivada) pedirDizendo(t *testing.T, dominio, fala string, passos ...iateste.Passo) ia.Resultado {
	t.Helper()
	return s.pedirDizendoEm(t, 2, dominio, fala, passos...)
}

// pedirDizendoEm põe a fala a tantos segundos de agora: 0, e o que o Caco lê para respondê-la vem depois dela, como na produção.
func (s *memoriaPrivada) pedirDizendoEm(t *testing.T, segundos int, dominio, fala string, passos ...iateste.Passo) ia.Resultado {
	t.Helper()
	s.e.mensagem = s.falar(t, false, segundos, fala)
	s.modelo = iateste.Novo(append([]iateste.Passo{classificou(dominio, 0.9)}, append(passos, iateste.Texto("ok"))...)...)
	s.n.modelo = s.modelo
	s.comEnsino(t)
	s.perguntar(t, s.e)
	ps := s.modelo.Pedidos()
	ms := ps[len(ps)-1].Mensagens
	if len(ms[len(ms)-1].Resultados) != 1 {
		t.Fatalf("%s: a ferramenta não rodou: %+v", dominio, ms)
	}
	return ms[len(ms)-1].Resultados[0]
}

// memorizarDepois roda o job da memória da última resposta, com o modelo querendo gravar o texto, e diz quantas vezes ele foi chamado.
func (s *memoriaPrivada) memorizarDepois(t *testing.T, texto string) int {
	t.Helper()
	var resposta, pedido pgtype.UUID
	s.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, texto, do_agente, criada_em) VALUES ($1, $2, 'ok', true, now() + interval '3 seconds')
		RETURNING id`, &resposta, s.e.tenant, s.e.conversa)
	s.scan(t, `SELECT id FROM pedidos_agente_interno WHERE mensagem_id = $1`, &pedido, s.e.mensagem)
	modelo := iateste.Novo(iateste.Texto(`{"operacoes":[{"acao":"lembrar","tipo":"fato","texto":"` + texto + `"}]}`))
	s.n.modelo = modelo
	if err := s.memoria().Memorizar(t.Context(), eventos.Recebido{TenantID: s.e.tenant, Dados: eventos.Dados{"usuarioId": s.e.usuario.String(),
		"conversaId": s.e.conversa.String(), "respostaId": resposta.String(), "pedidoId": pedido.String(), "resultado": resultadoRespondeu}}); err != nil {
		t.Fatal(err)
	}
	return len(modelo.Pedidos())
}

func (s memoriaPrivada) vivas(t *testing.T) int {
	t.Helper()
	return s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND esquecida_em IS NULL`, s.e.tenant)
}

// Itens 1, 2 e 6: grava na hora, sem cartão, também pelo ensino, e o job da mesma troca não grava de novo.
func TestLembrar_GravaNaHoraSemCartaoEUmaVez(t *testing.T) {
	for _, dominio := range []string{dominioNenhum, dominioEnsino} {
		s := novaMemoriaPrivada(t)
		r := s.pedirParaLembrar(t, dominio, lembrando(passageiro, "")...)
		if r.Erro || !strings.Contains(r.Conteudo, `"guardado":true`) || s.dono(t, passageiro, nil) != "pessoa" {
			t.Fatalf("%s: resultado = %+v", dominio, r)
		}
		if !strings.Contains(r.Conteudo, "só o que nenhuma ferramenta confirmou como feito") { // a tarefa pode já ter sido criada (spec 117)
			t.Errorf("%s: o que não foi feito = %s", dominio, r.Conteudo)
		}
		if n := s.contar(t, `SELECT count(*) FROM propostas_agente_interno WHERE tenant_id = $1`, s.e.tenant); n != 0 {
			t.Errorf("%s: cartões = %d", dominio, n)
		}
		if chamou := s.memorizarDepois(t, "Atende na sala dos fundos hoje"); chamou != 0 || s.vivas(t) != 1 {
			t.Errorf("%s: o job chamou o modelo %d vezes e ficaram %d memórias", dominio, chamou, s.vivas(t))
		}
	}
}

// Item 6: a gravação que falha é dita ao modelo, e o job ainda pode guardar.
func TestLembrar_FalhaEDitaEOJobAindaGuarda(t *testing.T) {
	for nome, leitura := range map[string]iateste.Passo{"banco recusa": leuDasFalas("lembrar", `a\u0000b`, ""), "nada nas falas": leuDasFalas("lembrar", " ", ""),
		"modelo fora do ar": iateste.Falha(ia.ErrIndisponivel)} {
		s := novaMemoriaPrivada(t)
		if r := s.pedirParaLembrar(t, dominioNenhum, iateste.Chamadas(pedeParaLembrar(passageiro, "")), leitura); !r.Erro || strings.Contains(r.Conteudo, "guardado") || s.vivas(t) != 0 {
			t.Fatalf("%s: resultado = %+v", nome, r)
		}
		if chamou := s.memorizarDepois(t, passageiro); chamou != 1 || s.vivas(t) != 1 {
			t.Errorf("%s: o job chamou o modelo %d vezes e ficaram %d memórias", nome, chamou, s.vivas(t))
		}
	}
}

// Item 5: o dono sai do código (specs 108 e 113), e a resposta sabe de quem ficou.
func TestLembrar_DonoDasSpecs108E113(t *testing.T) {
	for _, c := range []struct {
		nome, texto, resto string
		direcao, leuTarefa bool
		quero              string
	}{
		{"escritório por quem não é da direção", comum, `,"escritorio":true`, false, false, "pessoa"},
		{"escritório pela direção", comum, `,"escritorio":true`, true, false, "escritório"},
		{"direção depois de ler tarefa", comum, `,"escritorio":true`, true, true, "pessoa"},
		{"cita tarefa privada", "Ver " + tituloPrivado, `,"escritorio":true`, true, false, "pessoa"},
		{"cliente citado", "Maria Souza prefere ligação à tarde", "", false, false, "cliente"},
	} {
		s := novaMemoriaPrivada(t)
		nomes := map[pgtype.UUID]string{s.cliente(t, s.e.tenant, "Maria Souza"): "cliente"}
		if c.direcao {
			s.promover(t)
		}
		if c.leuTarefa {
			s.respostaDoCaco(t, s.e, []string{"listar_tarefas_da_lista"})
		} else {
			s.respostaDoCaco(t, s.e, []string{equipe.Lembrar.Nome}) // a própria ferramenta não conta como leitura de dado restrito
		}
		r := s.pedirParaLembrar(t, dominioNenhum, lembrando(c.texto, c.resto)...)
		if dono := s.dono(t, c.texto, nomes); dono != c.quero || !strings.Contains(r.Conteudo, `"de":["`+c.quero+`"]`) {
			t.Errorf("%s: ficou com %s, resultado = %+v", c.nome, dono, r)
		}
	}
}

// Spec 116, item 8: sobre cliente que não deu para identificar, fica com quem pediu, e a ferramenta manda dizer isso e pedir o nome.
func TestLembrar_ClienteNaoIdentificadoPedeONome(t *testing.T) {
	for _, c := range []struct{ nome, texto, resto string }{
		{"fora do cadastro", "Belmiro prefere ligação à tarde", `,"cliente":true`},
		{"serve a dois", "Evaristo prefere ligação à tarde", `,"cliente":true,"escritorio":true`},
	} {
		for _, porVoz := range []bool{false, true} {
			s := novaMemoriaPrivada(t)
			s.promover(t)
			s.cliente(t, s.e.tenant, "Evaristo Jurema")
			s.cliente(t, s.e.tenant, "Evaristo Mulungu")
			s.respostaDoCaco(t, s.e, []string{equipe.Lembrar.Nome})
			var de string
			if porVoz {
				gs, err := s.porVoz(t, sessao.Admin, "Caco, lembra disso", leuDasFalas("lembrar", c.texto, c.resto))
				if err != nil || len(gs) != 1 {
					t.Fatalf("%s: %+v, %v", c.nome, gs, err)
				}
				de = gs[0].De
			} else {
				de = s.pedirParaLembrar(t, dominioNenhum, lembrando(c.texto, c.resto)...).Conteudo
			}
			if s.dono(t, c.texto, nil) != "pessoa" || !strings.Contains(de, donoSemCliente) {
				t.Errorf("%s, por voz = %v: %s", c.nome, porVoz, de)
			}
		}
	}
}

// Spec 116, item 8: dito o nome completo, a memória que ficou com a pessoa passa ao cliente; a que já dizia o nome ficou com ela por vir de
// dado privado e não sai, nem a da conversa que leu tarefa.
func TestLembrar_ONomeCompletoLevaAoCliente(t *testing.T) {
	const completa = "Belmiro Juazeiro Tavares prefere ligação à tarde"
	for _, c := range []struct{ nome, antiga, leu, quero string }{
		{"agora disse", "Belmiro prefere ligação à tarde", equipe.Lembrar.Nome, "cliente"},
		{"já dizia", "Belmiro Juazeiro Tavares prefere ligação de manhã", equipe.Lembrar.Nome, "pessoa"},
		{"leu tarefa", "Belmiro prefere ligação à tarde", "listar_tarefas_da_lista", "pessoa"},
	} {
		s := novaMemoriaPrivada(t)
		nomes := map[pgtype.UUID]string{s.cliente(t, s.e.tenant, "Belmiro Juazeiro Tavares"): "cliente"}
		s.respostaDoCaco(t, s.e, []string{c.leu})
		antiga := s.guardar(t, s.e.usuario, c.antiga)
		r := s.pedirParaLembrar(t, dominioNenhum, iateste.Chamadas(pedeParaLembrar("x", "")), leuDasFalas("atualizar", completa, `,"id":"`+antiga.String()+`"`))
		if dono := s.dono(t, completa, nomes); dono != c.quero || !strings.Contains(r.Conteudo, `"de":["`+c.quero+`"]`) || s.vivas(t) != 1 {
			t.Errorf("%s: ficou com %s, %d vivas, resultado = %+v", c.nome, dono, s.vivas(t), r)
		}
	}
}

// Spec 108, item 7: o que a pessoa corrige substitui a antiga; repetir o mesmo texto não duplica.
func TestLembrar_CorrigeERepeteSemDuplicar(t *testing.T) {
	s := novaMemoriaPrivada(t)
	antiga := s.guardar(t, s.e.usuario, "Atende na sala da frente")
	s.pedirParaLembrar(t, dominioNenhum, iateste.Chamadas(pedeParaLembrar("x", "")), leuDasFalas("atualizar", passageiro, `,"id":"`+antiga.String()+`"`))
	s.pedirParaLembrar(t, dominioNenhum, lembrando(passageiro, "")...)
	if s.vivas(t) != 1 || s.dono(t, passageiro, nil) != "pessoa" || s.contar(t, `SELECT count(*) FROM caco_memorias WHERE id = $1 AND esquecida_em IS NOT NULL`, antiga) != 1 {
		t.Fatalf("ficaram %d memórias", s.vivas(t))
	}
}

// Spec 107, item 12: na conversa que leu a internet, só o que a pessoa disse vira memória, nunca o texto da página.
func TestLembrar_ConversaDaInternetSoGuardaAFalaDaPessoa(t *testing.T) {
	s := novaMemoriaPrivada(t)
	s.respostaDoCaco(t, s.e, []string{ferramentaDaInternet})
	s.pedirParaLembrar(t, dominioNenhum, lembrando(passageiro, "")...)
	if lido := s.modelo.Pedidos()[2].Mensagens[0].Texto; strings.Contains(lido, "Você recebeu R$ 10") || !strings.Contains(lido, "lembra disso") {
		t.Fatalf("a leitura recebeu a fala do Caco: %s", lido)
	}
	if s.vivas(t) != 1 || s.dono(t, passageiro, nil) != "pessoa" {
		t.Fatalf("ficaram %d memórias", s.vivas(t))
	}
}

// Item 4: gravada numa conversa, chega em conversa nova a qualquer área e à conversa livre; outra pessoa nunca a recebe.
func TestLembrar_ChegaEmConversaNovaSoAoDono(t *testing.T) {
	s := novaMemoriaPrivada(t)
	s.pedirParaLembrar(t, dominioNenhum, lembrando(passageiro, "")...)
	f := &agenteFalso{resposta: equipe.Resposta{Texto: "ok"}}
	s.n.agentes = Agentes{Financeiro: f, Analise: f, Tarefas: f, Agenda: f, Processos: f, Comercial: f, Atendimento: f, Ensino: f, Acervo: f,
		Email: f, Controladoria: f, Leis: f, Jurisprudencia: f, Registros: f}
	s.n.ComConsultaEstruturada(ligadaFixa(true))
	dono := s.e.usuario
	for _, dominio := range []string{dominioNenhum, dominioFinanceiro, dominioAnalise, dominioTarefas, dominioAgenda, dominioProcessos, dominioComercial, dominioAtend,
		dominioEnsino, dominioAcervo, dominioEmail, dominioControl, dominioLeis, dominioJurisp, dominioRegistros} {
		for _, pessoa := range []pgtype.UUID{dono, s.e.outro} {
			s.e.usuario = pessoa
			s.scan(t, `INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por) VALUES ($1, 'agente', 'Outra', $2) RETURNING id`, &s.e.conversa, s.e.tenant, pessoa)
			modelo := iateste.Novo(classificou(dominio, 0.9), iateste.Texto("ok"))
			s.n.modelo = modelo
			s.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto) VALUES ($1, $2, $3, 'em que sala eu atendo?') RETURNING id`,
				&s.e.mensagem, s.e.tenant, s.e.conversa, pessoa)
			s.perguntar(t, s.e)
			ultimo := modelo.Pedidos()[len(modelo.Pedidos())-1]
			recebeu := ultimo.Estavel + ultimo.Volatil
			if dominio != dominioNenhum {
				recebeu = f.pedidos[len(f.pedidos)-1].Base
			}
			if strings.Contains(recebeu, passageiro) != (pessoa == dono) {
				t.Errorf("%s: a memória devia chegar = %v", dominio, pessoa == dono)
			}
		}
	}
	if n := len(f.pedidos); n != 28 || slices.ContainsFunc(f.pedidos, func(p equipe.Pedido) bool { return p.Lembrar == nil }) {
		t.Errorf("%d pedidos às áreas", n)
	}
}
