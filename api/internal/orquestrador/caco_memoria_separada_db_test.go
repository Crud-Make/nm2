package orquestrador

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 108: a memória da pessoa, do escritório e de cada cliente, contra o Postgres.

func (s memoriaPrivada) cliente(t *testing.T, tenant pgtype.UUID, nome string) (id pgtype.UUID) {
	t.Helper()
	s.scan(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, $2) RETURNING id`, &id, tenant, nome)
	return id
}

func (s memoriaPrivada) guardarDoCliente(t *testing.T, tenant, cliente pgtype.UUID, texto string) (id pgtype.UUID) {
	t.Helper()
	s.scan(t, `INSERT INTO caco_memorias (tenant_id, cliente_id, tipo, texto) VALUES ($1, $2, 'combinado', $3) RETURNING id`, &id, tenant, cliente, texto)
	return id
}

// dizer manda a mensagem ao Caco com a pasta aberta e devolve o que ele recebeu de instrução: do agente da área ou, na
// área nenhum, da conversa livre.
func (s *memoriaPrivada) dizer(t *testing.T, dominio, texto, completa string, pasta pgtype.UUID) string {
	t.Helper()
	s.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto) VALUES ($1, $2, $3, $4) RETURNING id`,
		&s.e.mensagem, s.e.tenant, s.e.conversa, s.e.usuario, texto)
	buscas, continua := "[]", completa != ""
	if continua {
		buscas = fmt.Sprintf("[%q]", completa)
	}
	modelo := iateste.Novo(iateste.Texto(fmt.Sprintf(`{"dominio":%q,"confianca":0.9,"continua":%v,"buscas":%s}`, dominio, continua, buscas)), iateste.Texto("ok"))
	s.n.modelo, s.tarefas.resposta = modelo, equipe.Resposta{Texto: "ok"}
	r := recebidoDe(s.e, s.e.mensagem)
	if pasta.Valid {
		r.Dados["clienteId"] = pasta.String()
	}
	if err := s.n.Responder(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	if dominio == dominioNenhum {
		return modelo.Pedidos()[1].Estavel + modelo.Pedidos()[1].Volatil
	}
	return s.tarefas.pedidos[len(s.tarefas.pedidos)-1].Base
}

func TestMemoriaSeparada_ClienteSoNaConversaDele(t *testing.T) {
	s := novaMemoriaPrivada(t)
	fora := s.equipe(t)
	ids := map[string]pgtype.UUID{"maria": s.cliente(t, s.e.tenant, "Maria Souza"), "joao": s.cliente(t, s.e.tenant, "João Lima"),
		"otavio1": s.cliente(t, s.e.tenant, "Otávio Prado"), "otavio2": s.cliente(t, s.e.tenant, "Otávio Prado"), "alheio": s.cliente(t, fora.tenant, "Maria Souza"),
		"bia": s.cliente(t, s.e.tenant, "Bia Aroeira"), "empresa": s.cliente(t, s.e.tenant, "Zênite Prado")} // a equipe do teste também se chama Bia
	s.scan(t, `UPDATE clientes SET cpf_cnpj = '00.000.000/0001-91' WHERE id = $1 RETURNING id`, new(pgtype.UUID), ids["empresa"])
	for nome, id := range ids {
		tenant := s.e.tenant
		if nome == "alheio" {
			tenant = fora.tenant
		}
		s.guardarDoCliente(t, tenant, id, "decidimos o acordo de "+nome)
	}
	s.guardar(t, s.e.outro, "decidimos o acordo de colega")
	s.guardar(t, pgtype.UUID{}, comum)
	for _, c := range []struct{ texto, completa, pasta, quero string }{
		{"o que decidimos do acordo da Maria Souza?", "", "", "maria"},
		{"o que decidimos do acordo do joao lima?", "", "", "joao"},
		{"o que decidimos do acordo?", "", "", ""},
		{"o que decidimos do acordo?", "", "maria", "maria"},
		{"e do acordo do João Lima?", "", "maria", "joao"},
		{"o que decidimos do acordo do Otávio Prado?", "", "", ""},
		{"o que decidimos do acordo do Otávio Prado?", "", "otavio1", "otavio1"},
		{"compare o acordo da Maria Souza com o do João Lima", "", "", ""},
		{"o que decidimos do acordo?", "", "alheio", ""},
		{"e o que decidimos com ela?", "o que decidimos do acordo da Maria Souza?", "", "maria"},
		// spec 116, itens 6 e 7: o primeiro nome sozinho
		{"o que decidimos do acordo do seu joao?", "", "", "joao"},
		{"o que decidimos do acordo da Maria?", "", "", "maria"},
		{"e o que decidimos com ela?", "o que decidimos do acordo da Maria?", "", "maria"},
		{"o que decidimos do acordo da Maria Silva?", "", "", ""},
		{"e o acordo da Maria, o que decidimos?", "o que decidimos do acordo da Maria Silva?", "", ""},
		{"o que decidimos do acordo da Maria?", "", "joao", "joao"},
		{"o que decidimos do acordo do Otávio?", "", "", ""},
		{"o que decidimos do acordo do Otávio?", "", "maria", "maria"},
		{"o que decidimos do acordo da Bia?", "", "", ""},
		{"o que decidimos do acordo da dona Bia?", "", "", "bia"},
		{"o que decidimos do acordo da Zênite?", "", "", ""},
	} {
		for _, dominio := range []string{dominioTarefas, dominioNenhum} {
			got := s.dizer(t, dominio, c.texto, c.completa, ids[c.pasta])
			for _, nome := range []string{"colega", "maria", "joao", "otavio1", "otavio2", "alheio", "bia", "empresa"} {
				if strings.Contains(got, "acordo de "+nome) != (nome == c.quero) {
					t.Errorf("%s, %q com a pasta %q: memória de %s no contexto = %v", dominio, c.texto, c.pasta, nome, nome != c.quero)
				}
			}
			if !strings.Contains(got, comum) {
				t.Errorf("%s, %q: faltou a do escritório", dominio, c.texto)
			}
		}
	}
}

// Spec 117: o nome que serve a mais de um cliente com memória chega a quem responde como dúvida, sem o que a memória diz, e só para
// quem pode vê-la.
func TestMemoriaSeparada_AvisaDoNomeDeMaisDeUm(t *testing.T) {
	const pergunta = "que horas eu ligo pro seu Otávio?"
	guardar := func(t *testing.T, s memoriaPrivada, texto string) (id pgtype.UUID) {
		s.cliente(t, s.e.tenant, "Otávio Lima")
		id = s.cliente(t, s.e.tenant, "Otávio Prado")
		s.guardarDoCliente(t, s.e.tenant, id, texto)
		return id
	}
	for _, c := range []struct {
		nome, pergunta, completa string
		preparar                 func(*testing.T, memoriaPrivada)
		avisa                    bool
	}{
		{"com memória", pergunta, "", func(t *testing.T, s memoriaPrivada) { guardar(t, s, "atende às 19h") }, true},
		{"nome só na forma completa", "e que horas eu ligo pra ele?", pergunta, func(t *testing.T, s memoriaPrivada) { guardar(t, s, "atende às 19h") }, true},
		{"nome inteiro", "que horas eu ligo pro Otávio Prado?", "", func(t *testing.T, s memoriaPrivada) { guardar(t, s, "atende às 19h") }, false},
		{"sem memória", pergunta, "", func(t *testing.T, s memoriaPrivada) {
			s.cliente(t, s.e.tenant, "Otávio Lima")
			s.cliente(t, s.e.tenant, "Otávio Prado")
		}, false},
		{"esquecida", pergunta, "", func(t *testing.T, s memoriaPrivada) {
			s.mudar(t, "UPDATE caco_memorias SET esquecida_em = now() WHERE cliente_id = $1", guardar(t, s, "atende às 19h"))
		}, false},
		{"cliente travado", pergunta, "", func(t *testing.T, s memoriaPrivada) {
			s.mudar(t, "UPDATE clientes SET processamento_autorizado = false WHERE id = $1", guardar(t, s, "atende às 19h"))
		}, false},
		{"cita tarefa privada", pergunta, "", func(t *testing.T, s memoriaPrivada) { guardar(t, s, "atende às 19h: "+tituloPrivado) }, false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			c.preparar(t, s)
			s.dizer(t, dominioTarefas, "bom dia", "", pgtype.UUID{}) // a forma completa só vale com conversa antes
			instrucoes := s.dizer(t, dominioTarefas, c.pergunta, c.completa, pgtype.UUID{})
			base := s.tarefas.pedidos[len(s.tarefas.pedidos)-1].Base
			if strings.Contains(base, nomeDeMaisDeUm) != c.avisa || c.avisa && strings.Contains(instrucoes+base, "19h") {
				t.Errorf("avisa = %v, quero %v", !c.avisa, c.avisa)
			}
			s.dizer(t, dominioNenhum, c.pergunta, c.completa, pgtype.UUID{})
			if livre := s.n.modelo.(*iateste.Falso).Pedidos()[1]; strings.Contains(livre.Volatil, nomeDeMaisDeUm) != c.avisa {
				t.Errorf("conversa livre: avisa = %v, quero %v", !c.avisa, c.avisa)
			}
		})
	}
}

// Spec 117: a base que não trouxe nada não cala o aviso, e a resposta sem data vale; o modelo fora do ar deixa o "não encontrei".
func TestMemoriaSeparada_AvisaTambemSemTrecho(t *testing.T) {
	const pergunta = "que horas eu ligo pro Otávio Prado?"
	const duvida = "Em geral, das 9h às 18h, mas pode haver exceção anotada: abra a pasta dele."
	for nome, c := range map[string]struct {
		classificou string
		passo       iateste.Passo
		quer        string
	}{
		"acervo":            {`{"dominio":"acervo","confianca":0.9,"buscas":[]}`, iateste.Texto(duvida), duvida},
		"sem área":          {comBusca, iateste.Texto(duvida), duvida},
		"modelo fora do ar": {`{"dominio":"acervo","confianca":0.9,"buscas":[]}`, iateste.Falha(ia.ErrIndisponivel), acervo.SemAcervo},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t, iateste.Texto(c.classificou), c.passo)
			s.n.agentes.Acervo = &agenteFalso{resposta: equipe.Resposta{Texto: acervo.SemAcervo, Ferramentas: []string{"consultar_acervo"}}}
			s.cliente(t, s.e.tenant, "Otávio de Lima Prado")
			s.guardarDoCliente(t, s.e.tenant, s.cliente(t, s.e.tenant, "Otávio Prado"), "atende às 19h")
			s.scan(t, `UPDATE chat_mensagens SET texto = $2 WHERE id = $1 RETURNING id`, &s.e.mensagem, s.e.mensagem, pergunta)
			s.perguntar(t, s.e)
			if got := s.respostas(t, s.e); len(got) != 1 || got[0] != c.quer {
				t.Errorf("respostas = %q", got)
			}
			ps := s.modelo.Pedidos()
			if livre := ps[len(ps)-1]; len(ps) != 2 || !strings.Contains(livre.Volatil, nomeDeMaisDeUm) || strings.Contains(livre.Estavel+livre.Volatil, "19h") {
				t.Errorf("%d chamadas; a conversa livre recebeu %s", len(ps), livre.Volatil)
			}
		})
	}
	for _, diz := range []string{"não pergunte o nome de novo", "com a pasta do cliente aberta", "sem dizer de qual", "O que as ferramentas mostram"} {
		if !strings.Contains(nomeDeMaisDeUm, diz) {
			t.Errorf("o aviso não diz %q", diz)
		}
	}
}

// memorizarCom roda o job depois de uma resposta sobre o cliente dado, com as operações que o modelo devolveu, e diz o que o
// modelo leu.
func (s *memoriaPrivada) memorizarCom(t *testing.T, cliente pgtype.UUID, ferramentas []string, operacoes string) string {
	t.Helper()
	if s.contar(t, `SELECT count(*) FROM pedidos_agente_interno WHERE mensagem_id = $1`, s.e.mensagem) > 0 { // a fala sem pedido conta como voz
		s.e.mensagem = s.falar(t, false, 0, "e agora?")
	}
	if len(ferramentas) > 0 { // são da fala de antes: as da própria não prendem (spec 117)
		s.pedidoCom(t, s.e.mensagem, ferramentas)
		s.e.mensagem = s.falar(t, false, 0, "anote")
	}
	resposta := s.respostaDoCaco(t, s.e, []string{})
	var pedido pgtype.UUID
	s.scan(t, `UPDATE pedidos_agente_interno SET cliente_id = $2 WHERE mensagem_id = $1 RETURNING id`, &pedido, s.e.mensagem, cliente)
	modelo := iateste.Novo(iateste.Texto(`{"operacoes":[` + operacoes + `]}`))
	s.n.modelo = modelo
	if err := s.memoria().Memorizar(t.Context(), eventos.Recebido{TenantID: s.e.tenant, Dados: eventos.Dados{"usuarioId": s.e.usuario.String(),
		"conversaId": s.e.conversa.String(), "respostaId": resposta.String(), "pedidoId": pedido.String(), "resultado": resultadoRespondeu}}); err != nil {
		t.Fatal(err)
	}
	return modelo.Pedidos()[0].Mensagens[0].Texto
}

func (s memoriaPrivada) dono(t *testing.T, texto string, nomes map[pgtype.UUID]string) string {
	t.Helper()
	var usuario, cliente pgtype.UUID
	if err := s.pool.QueryRow(t.Context(), `SELECT usuario_id, cliente_id FROM caco_memorias WHERE tenant_id = $1 AND texto = $2
		AND esquecida_em IS NULL`, s.e.tenant, texto).Scan(&usuario, &cliente); err != nil {
		t.Fatalf("%q: %v", texto, err)
	}
	switch {
	case usuario == s.e.usuario && !cliente.Valid:
		return "pessoa"
	case usuario.Valid:
		return "outra pessoa"
	case cliente.Valid:
		return nomes[cliente]
	}
	return "escritório"
}

func TestMemoriaSeparada_DonoDecididoPeloCodigo(t *testing.T) {
	const maria, joao = "maria", "joao"
	for _, c := range []struct {
		nome, conversa, op, texto, quero string
		ferramentas                      []string
	}{
		{"sobre o cliente da conversa", maria, `"cliente":true`, "Paga em 3 vezes", maria, nil},
		{"o modelo também disse escritório", maria, `"cliente":true,"escritorio":true`, "Paga em 3 vezes", maria, nil},
		{"sem cliente na conversa", "", `"cliente":true`, "Paga em 3 vezes", "pessoa", nil},
		{"id escrito pelo modelo", "", `"cliente":true,"clienteId":"ID"`, "Paga em 3 vezes", "pessoa", nil},
		{"cita outro cliente", maria, `"cliente":true`, "João Lima paga em 3 vezes", joao, nil},
		{"o modelo não disse que é do cliente", "", `"escritorio":true`, "João Lima paga em 3 vezes", joao, nil},
		{"nome que serve a dois", "", `"cliente":true`, "Otávio Prado paga em 3 vezes", "pessoa", nil},
		{"nome curto", "", `"cliente":true`, "João paga em 3 vezes", joao, nil}, // spec 116, itens 6 e 7
		{"nome curto de quem o modelo não disse que é cliente", "", `"escritorio":true`, "João do cartório atende até as 15h", "escritório", nil},
		{"nome curto não troca o cliente da conversa", maria, `"cliente":true`, "João paga em 3 vezes", maria, nil},
		{"do escritório", maria, `"escritorio":true`, "Fecha às 18h", "escritório", nil},
		{"da pessoa", maria, `"escritorio":false`, "Prefere tópicos", "pessoa", nil},
		{"cita tarefa privada", maria, `"cliente":true`, "Resolver " + tituloPrivado, "pessoa", nil},
		{"leu tarefa", maria, `"cliente":true`, "Paga em 3 vezes", "pessoa", []string{"listar_tarefas_da_lista"}},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			ids := map[string]pgtype.UUID{maria: s.cliente(t, s.e.tenant, "Maria Souza"), joao: s.cliente(t, s.e.tenant, "João Lima")}
			s.cliente(t, s.e.tenant, "Otávio Prado")
			s.cliente(t, s.e.tenant, "Otávio Prado")
			s.promover(t)
			op := fmt.Sprintf(`{"acao":"lembrar","tipo":"combinado","texto":%q,%s}`, c.texto, strings.ReplaceAll(c.op, "ID", ids[maria].String()))
			s.memorizarCom(t, ids[c.conversa], append([]string{}, c.ferramentas...), op)
			if got := s.dono(t, c.texto, map[pgtype.UUID]string{ids[maria]: maria, ids[joao]: joao}); got != c.quero {
				t.Errorf("dono = %s, quero %s", got, c.quero)
			}
		})
	}
}

func TestMemoriaSeparada_DecisaoNovaSubstituiAntiga(t *testing.T) {
	s := novaMemoriaPrivada(t)
	maria, joao := s.cliente(t, s.e.tenant, "Maria Souza"), s.cliente(t, s.e.tenant, "João Lima")
	antiga := s.guardarDoCliente(t, s.e.tenant, maria, "Acordo em 3 vezes")
	doJoao := s.guardarDoCliente(t, s.e.tenant, joao, "Acordo à vista")
	doColega := s.guardar(t, s.e.outro, "Acordo do colega")
	atualizar := func(id pgtype.UUID, texto string) string {
		return fmt.Sprintf(`{"acao":"atualizar","id":%q,"tipo":"combinado","texto":%q}`, id.String(), texto)
	}
	visto := s.memorizarCom(t, maria, []string{}, atualizar(antiga, "Acordo em 5 vezes")+","+atualizar(doJoao, "x")+","+atualizar(doColega, "x")+
		fmt.Sprintf(`,{"acao":"esquecer","id":%q}`, doJoao.String()))
	if !strings.Contains(visto, "Acordo em 3 vezes") || strings.Contains(visto, "à vista") || strings.Contains(visto, "colega") {
		t.Errorf("o job viu: %s", visto)
	}
	if n := s.contar(t, `SELECT count(*) FROM caco_memorias a JOIN caco_memorias n ON n.id = a.substituida_por WHERE a.id = $1
		AND a.esquecida_em IS NOT NULL AND a.texto = 'Acordo em 3 vezes' AND n.texto = 'Acordo em 5 vezes' AND n.cliente_id = $2 AND n.usuario_id IS NULL`,
		antiga, maria); n != 1 {
		t.Error("a antiga não ficou no histórico ligada à nova")
	}
	if s.texto(t, doJoao) != "Acordo à vista" || s.texto(t, doColega) != "Acordo do colega" {
		t.Error("mexeu em memória de outro dono")
	}
	for _, acao := range []string{"atualizar", acaoRepetir, "esquecer"} { // o SQL também segura, sem a conferência de antes
		if err := s.memoria().aplicarMemoria(t.Context(), s.e.tenant, s.e.usuario, pgtype.UUID{}, operacaoDeMemoria{Acao: acao, ID: doJoao.String(),
			Tipo: "fato", Texto: "x", clienteID: maria}); err != nil {
			t.Fatal(err)
		}
	}
	if s.texto(t, doJoao) != "Acordo à vista" {
		t.Error("sem a conferência, mexeu na memória de outro cliente")
	}
	got := s.dizer(t, dominioTarefas, "o que decidimos do acordo em 3 vezes da Maria Souza?", "", pgtype.UUID{})
	if strings.Contains(got, "3 vezes") || !strings.Contains(got, "cliente Maria Souza, ") || !strings.Contains(got, "Acordo em 5 vezes") {
		t.Errorf("contexto = %s", got)
	}
	// o fato de um cliente não entra na do escritório pela atualização
	doEscritorio := s.guardar(t, pgtype.UUID{}, comum)
	s.memorizarCom(t, pgtype.UUID{}, []string{}, atualizar(doEscritorio, "João Lima vem às 18h"))
	if s.texto(t, doEscritorio) != comum || s.dono(t, "João Lima vem às 18h", map[pgtype.UUID]string{joao: "joao"}) != "joao" {
		t.Error("o fato do cliente foi para a memória do escritório")
	}
}

func TestMemoriaSeparada_DecisaoAntigaVoltaPelaPalavra(t *testing.T) {
	s := novaMemoriaPrivada(t)
	antiga := s.guardar(t, pgtype.UUID{}, "Decidimos trocar a mobília da recepção")
	esquecida := s.guardar(t, pgtype.UUID{}, "A recepção fica com a mobília velha")
	s.guardar(t, s.e.outro, "Mobília da recepção: pessoal do colega")
	s.guardar(t, pgtype.UUID{}, "Mobília da recepção: "+tituloPrivado)
	s.scan(t, `UPDATE caco_memorias SET criada_em = '2026-03-12 12:00-03', atualizada_em = '2026-03-12 12:00-03' WHERE tenant_id = $1 AND id = $2 RETURNING id`,
		&antiga, s.e.tenant, antiga)
	for i := range memoriasNoContexto + 5 {
		s.guardar(t, pgtype.UUID{}, fmt.Sprintf("Nota %d do café", i))
	}
	if err := s.memoria().EsquecerMemoria(t.Context(), s.leitores["admin"], esquecida); err != nil {
		t.Fatal(err)
	}
	got := s.dizer(t, dominioTarefas, "o que decidimos sobre a MOBILIA da recepcao?", "", pgtype.UUID{})
	if !strings.Contains(got, "[fato, escritório, 12/03/2026] Decidimos trocar a mobília da recepção") {
		t.Errorf("a decisão antiga não voltou: %s", got)
	}
	if strings.Contains(got, "velha") || strings.Contains(got, "colega") || strings.Contains(got, tituloPrivado) {
		t.Errorf("a busca por palavra vazou: %s", got)
	}
	if n := strings.Count(got, "\n- [fato, "); n != memoriasNoContexto {
		t.Errorf("memórias = %d, quero %d", n, memoriasNoContexto)
	}
	if got = s.dizer(t, dominioTarefas, "e aí?", "", pgtype.UUID{}); strings.Contains(got, "mobília") || !strings.Contains(got, "Nota 44") {
		t.Errorf("sem assunto, só as recentes: %s", got)
	}
}

func TestMemoriaSeparada_VozERodada(t *testing.T) {
	s := novaMemoriaPrivada(t)
	s.guardarDoCliente(t, s.e.tenant, s.cliente(t, s.e.tenant, "Maria Souza"), "Acordo em 3 vezes")
	for assunto, quer := range map[string]bool{"": false, "acordo em 3 vezes": false, "acordo da Maria Souza": true, "acordo do João Lima": false} {
		ms, err := MemoriasContexto(t.Context(), s.pool, s.leitores["fora"], assunto, 40, nil)
		if err != nil || slices.ContainsFunc(ms, func(m Memoria) bool {
			return strings.HasPrefix(m.Linha, "[combinado, cliente Maria Souza, ") && strings.HasSuffix(m.Linha, "] Acordo em 3 vezes")
		}) != quer || !quer && len(ms) != 0 {
			t.Errorf("%q: %+v, %v", assunto, ms, err)
		}
	}
}

func TestMemoriaSeparada_Tela(t *testing.T) {
	s := novaMemoriaPrivada(t)
	maria := s.cliente(t, s.e.tenant, "Maria Souza")
	id := s.guardarDoCliente(t, s.e.tenant, maria, "Acordo em 3 vezes")
	q := s.leitores["fora"]
	if _, corpo := s.pedir(t, s.memoria().listarMemoriasHTTP, q, id, ""); !strings.Contains(corpo, `"clienteNome":"Maria Souza"`) || !strings.Contains(corpo, maria.String()) {
		t.Errorf("lista = %s", corpo)
	}
	for _, escopo := range []string{"minhas", "escritorio"} {
		if ms, err := s.memoria().ListarMemorias(t.Context(), q, escopo); err != nil || len(ms) != 0 {
			t.Errorf("%s: %+v, %v", escopo, ms, err)
		}
	}
	if st, r := s.pedir(t, s.memoria().editarMemoriaHTTP, q, id, `{"texto":"Resolver `+tituloPrivado+`"}`); st != http.StatusBadRequest {
		t.Errorf("tarefa privada na do cliente: %d %s", st, r)
	}
	if st, r := s.pedir(t, s.memoria().editarMemoriaHTTP, q, id, `{"texto":"Acordo em 4 vezes"}`); st != http.StatusOK || s.texto(t, id) != "Acordo em 4 vezes" {
		t.Errorf("editar: %d %s", st, r)
	}
	outro := s.equipe(t)
	arquivar := func(quando string) {
		s.scan(t, `UPDATE clientes SET arquivado_em = `+quando+` WHERE id = $1 RETURNING id`, &maria, maria)
	}
	naoVe := func(nome string, q sessao.Identidade) {
		_, corpo := s.pedir(t, s.memoria().listarMemoriasHTTP, q, id, "")
		editar, _ := s.pedir(t, s.memoria().editarMemoriaHTTP, q, id, `{"texto":"x"}`)
		apagar, _ := s.pedir(t, s.memoria().esquecerMemoriaHTTP, q, id, "")
		if strings.Contains(corpo, "Acordo") || editar != http.StatusNotFound || apagar != http.StatusNotFound {
			t.Errorf("%s: %s, editar %d, apagar %d", nome, corpo, editar, apagar)
		}
	}
	naoVe("outro escritório", sessao.Identidade{TenantID: outro.tenant, UsuarioID: outro.usuario, Papel: sessao.Admin})
	arquivar("now()")
	naoVe("cliente arquivado", q)
	arquivar("NULL")
	if st, _ := s.pedir(t, s.memoria().esquecerMemoriaHTTP, q, id, ""); st != http.StatusNoContent {
		t.Errorf("apagar: %d", st)
	}
	s.guardarDoCliente(t, s.e.tenant, maria, "Outra")
	s.scan(t, `DELETE FROM clientes WHERE id = $1 RETURNING id`, &maria, maria)
	if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1`, s.e.tenant); n != 0 {
		t.Errorf("cliente apagado deixou %d memórias para o escritório", n)
	}
}

func TestMemoriaSeparada_AvaliacaoSobreCliente(t *testing.T) {
	for _, c := range []struct {
		nome, motivo, certa, quero string
		naPasta                    bool
	}{
		{"pasta aberta", "", "São 3 vezes", "maria", true},
		{"só o motivo", "trocou o número", "", "maria", true},
		{"nome citado", "", "Para Maria Souza são 3 vezes", "maria", false},
		{"nome que serve a dois", "", "Para Otávio Prado são 3 vezes", "pessoa", false},
		{"sem cliente", "", "São 3 vezes", "escritório", false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			maria := s.cliente(t, s.e.tenant, "Maria Souza")
			s.cliente(t, s.e.tenant, "Otávio Prado")
			s.cliente(t, s.e.tenant, "Otávio Prado")
			anotadas := 0
			av := s.avaliacao(anotaNaBase(&anotadas))
			msg := s.respostaDoCaco(t, s.e, []string{"consultar_recebimentos"})
			if c.naPasta {
				s.scan(t, `UPDATE pedidos_agente_interno SET cliente_id = $2 WHERE mensagem_id = $1 RETURNING id`, new(pgtype.UUID), s.e.mensagem, maria)
			}
			admin := sessao.Identidade{TenantID: s.e.tenant, UsuarioID: s.e.usuario, Papel: sessao.Admin}
			if _, err := av.AvaliarResposta(t.Context(), admin, msg, -1, c.motivo, c.certa); err != nil {
				t.Fatal(err)
			}
			var texto string
			s.scan(t, `SELECT texto FROM caco_memorias WHERE tenant_id = $1 AND tipo = 'correcao'`, &texto, s.e.tenant)
			if got := s.dono(t, texto, map[pgtype.UUID]string{maria: "maria"}); got != c.quero || (anotadas == 1) != (c.quero == "escritório") {
				t.Errorf("dono = %s, FAQ = %d", got, anotadas)
			}
			if strings.Contains(texto, "eu disse") != (c.quero == "pessoa") { // a resposta saiu de dado só da direção
				t.Errorf("a memória de %s: %q", c.quero, texto)
			}
			if _, err := av.AvaliarResposta(t.Context(), admin, msg, 1, "", ""); err != nil {
				t.Fatal(err)
			}
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND tipo = 'correcao' AND esquecida_em IS NULL`, s.e.tenant); n != 0 {
				t.Errorf("a correção trocada ficou: %d", n)
			}
		})
	}
}
