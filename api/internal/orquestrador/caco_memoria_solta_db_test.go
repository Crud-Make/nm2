package orquestrador

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	antesDaJandira = "Jandira Umbuzeiro só pode às 14h"
	agoraDaJandira = "Jandira Umbuzeiro só pode às 15h"
)

// mudar muda no banco uma coisa que existe.
func (s memoriaPrivada) mudar(t *testing.T, sql string, args ...any) {
	t.Helper()
	if tag, err := s.pool.Exec(t.Context(), sql, args...); err != nil || tag.RowsAffected() == 0 {
		t.Fatalf("%s: %v, %v", sql, tag, err)
	}
}

func (s memoriaPrivada) semEspacoPrivado(t *testing.T) {
	t.Helper()
	s.mudar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1 AND privado`, s.e.tenant)
}

// Spec 116, item 29: só prende a memória de quem leu a ferramenta que hoje mostra algo restrito no escritório. Lida a que não mostra, o que
// se manda lembrar é do cliente e o colega recebe; a corrigida sai do lugar da antiga.
func TestMemoriaSolta_SoPrendeSeHaAlgoRestrito(t *testing.T) {
	semPrivado := func(t *testing.T, s memoriaPrivada) { s.semEspacoPrivado(t) }
	semTarefa := func(t *testing.T, s memoriaPrivada) {
		s.mudar(t, `DELETE FROM tarefas WHERE tenant_id = $1`, s.e.tenant)
	}
	travado := func(t *testing.T, s memoriaPrivada) {
		s.semEspacoPrivado(t)
		s.mudar(t, `UPDATE clientes SET processamento_autorizado = false WHERE id = $1`, s.cliente(t, s.e.tenant, "Clécio Travado"))
	}
	deArea := func(t *testing.T, s memoriaPrivada) {
		s.semEspacoPrivado(t)
		s.mudar(t, `WITH f AS (INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por, areas)
				VALUES ($1, 'Export.md', 'faq', 'x', 'h', $2, '{financeiro}') RETURNING id),
			v AS (INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo) SELECT $1, id, 1, 'm', 'h' FROM f RETURNING id, fonte_id)
			INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding, tarefa_id)
			SELECT $1, id, fonte_id, 0, 'x', array_fill(0.1::real, ARRAY[1536])::vector, '86abc' FROM v`, s.e.tenant, s.e.usuario)
		s.mudar(t, `UPDATE fontes_conhecimento f SET versao_ativa_id = v.id FROM versoes_conhecimento v WHERE v.fonte_id = f.id AND f.tenant_id = $1`, s.e.tenant)
	}
	for nome, c := range map[string]struct {
		escritorio func(*testing.T, memoriaPrivada)
		papel      sessao.Papel
		leu        string
		prende     bool
	}{
		"histórico":          {semPrivado, sessao.Atendente, "ver_historico_do_cliente", false},
		"operação":           {semPrivado, sessao.Atendente, "ver_operacao", false},
		"tarefa pelo ID":     {semPrivado, sessao.Atendente, "ver_tarefa_clickup", false},
		"tarefas da lista":   {semPrivado, sessao.Atendente, "listar_tarefas_da_lista", false},
		"acervo":             {semPrivado, sessao.Atendente, "consultar_acervo", true},
		"ligação":            {semPrivado, sessao.Atendente, "ver_ligacao", true},
		"direção, histórico": {semPrivado, sessao.Admin, "ver_historico_do_cliente", false},
		"direção, operação com tarefa de colega":     {semPrivado, sessao.Admin, "ver_operacao", true},
		"direção, e-mail":                            {semPrivado, sessao.Admin, "listar_emails", true},
		"há tarefa privada, histórico":               {nil, sessao.Atendente, "ver_historico_do_cliente", true},
		"há tarefa privada, direção":                 {nil, sessao.Admin, "ver_historico_do_cliente", true},
		"espaço privado sem tarefa, histórico":       {semTarefa, sessao.Atendente, "ver_historico_do_cliente", false},
		"espaço privado sem tarefa, nome das listas": {semTarefa, sessao.Atendente, "listar_listas", true},
		"cliente travado, equipe":                    {travado, sessao.Atendente, "ver_historico_do_cliente", false},
		"cliente travado, direção":                   {travado, sessao.Admin, "ver_historico_do_cliente", true},
		"texto de uma área, tarefa pelo ID":          {deArea, sessao.Atendente, "ver_tarefa_clickup", true},
		"texto de uma área, histórico":               {deArea, sessao.Atendente, "ver_historico_do_cliente", false},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			if c.escritorio != nil {
				c.escritorio(t, s)
			}
			if c.papel == sessao.Admin {
				s.promover(t)
			}
			jandira := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")
			antiga := s.guardarDoCliente(t, s.e.tenant, jandira, antesDaJandira)
			s.respostaDoCaco(t, s.e, []string{c.leu})
			r := s.pedirDizendo(t, dominioNenhum, "não, a Jandira Umbuzeiro é às 15h", iateste.Chamadas(pedeParaLembrar("x", "")),
				leuDasFalas("atualizar", agoraDaJandira, `,"id":"`+antiga.String()+`"`))
			quero, texto := "cliente", agoraDaJandira
			if c.prende {
				quero, texto = "pessoa", antesDaJandira
			}
			if dono := s.dono(t, agoraDaJandira, map[pgtype.UUID]string{jandira: "cliente"}); r.Erro || dono != quero || strings.Contains(r.Conteudo, avisoDaAntiga) != c.prende {
				t.Errorf("ficou com %s, quer %s; a ferramenta disse %s", dono, quero, r.Conteudo)
			}
			ms, err := memoriasDoContexto(t.Context(), s.pool, quem(s.e.tenant, s.e.outro), jandira, "", memoriasNoContexto)
			if err != nil || len(ms) != 1 || ms[0].Texto != texto {
				t.Errorf("o colega recebe %+v, %v; quer %q", ms, err, texto)
			}
		})
	}
}

// Na voz não se sabe o que o Caco leu: a correção fica com a pessoa, e ela ouve que a do cliente continua para os outros. A que ela pediu só
// para si também; a memória nova, que não corrige nenhuma, não.
func TestMemoriaSolta_AvisaDaAntiga(t *testing.T) {
	for nome, c := range map[string]struct {
		fala, acao string
		avisa      bool
	}{
		"corrige":         {"não, a Jandira Umbuzeiro é às 15h", "atualizar", true},
		"corrige para si": {"só pra mim: a Jandira Umbuzeiro é às 15h", "atualizar", true},
		"nova":            {"lembra que a Jandira Umbuzeiro só pode às 15h", "lembrar", false},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			antiga := s.guardarDoCliente(t, s.e.tenant, s.cliente(t, s.e.tenant, "Jandira Umbuzeiro"), antesDaJandira)
			gs, err := s.porVoz(t, sessao.Atendente, c.fala, leuDasFalas(c.acao, agoraDaJandira, `,"cliente":true,"id":"`+antiga.String()+`"`))
			if err != nil || len(gs) != 1 || gs[0].De != "pessoa" || (gs[0].Aviso == avisoDaAntiga) != c.avisa || s.texto(t, antiga) != antesDaJandira {
				t.Errorf("guardou %+v, %v", gs, err)
			}
		})
	}
}

// foraDoAr é o banco em que a leitura cuja query tem o nome dado falha.
type foraDoAr struct {
	db.DBTX
	query string
}

func (b foraDoAr) falha(sql string) bool { return strings.Contains(sql, "name: "+b.query+" ") }

func (b foraDoAr) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if b.falha(sql) {
		return nil, errors.New("fora do ar")
	}
	return b.DBTX.Query(ctx, sql, args...)
}

func (b foraDoAr) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if b.falha(sql) {
		return semLinha{}
	}
	return b.DBTX.QueryRow(ctx, sql, args...)
}

type semLinha struct{}

func (semLinha) Scan(...any) error { return errors.New("fora do ar") }

// Sem conseguir ler se há algo restrito, prende.
func TestMemoriaSolta_FalhaAoLerPrende(t *testing.T) {
	s := novaMemoriaPrivada(t)
	s.semEspacoPrivado(t)
	s.promover(t)
	s.respostaDoCaco(t, s.e, []string{"ver_historico_do_cliente"})
	s.e.mensagem = s.falar(t, false, 2, "guarda")
	s.pedidoCom(t, s.e.mensagem, []string{})
	q := quem(s.e.tenant, s.e.usuario)
	q.Papel = sessao.Admin
	o := operacaoDeMemoria{Acao: "lembrar", Texto: agoraDaJandira, clienteID: s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")}
	for _, query := range []string{"", "TitulosDeEspacoPrivado", "ClientesTravados", "TemTarefaRestrita"} {
		fica, err := ficaComAPessoa(t.Context(), foraDoAr{s.pool, query}, q, s.e.conversa, s.e.mensagem, memoriaLida{}, o, antesDaFala)
		if err != nil || fica != (query != "") {
			t.Errorf("com %q fora do ar: fica com a pessoa = %v, %v", query, fica, err)
		}
	}
}

// O 👎 que corrige segue a mesma regra. O que vai para a base, a resposta dada e o cartão de ensinar, não se solta: o histórico já é um caso.
func TestMemoriaSolta_NoPolegarParaBaixo(t *testing.T) {
	for nome, c := range map[string]struct {
		papel sessao.Papel
		leu   string
		dono  string
	}{
		"equipe, histórico":  {sessao.Atendente, "ver_historico_do_cliente", "cliente"},
		"direção, histórico": {sessao.Admin, "ver_historico_do_cliente", "cliente"},
		"direção, operação":  {sessao.Admin, "ver_operacao", "pessoa"},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			jandira := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")
			var veio conhecimento.Sugestao
			av := s.avaliacao(func(_ sessao.Identidade, g conhecimento.Sugestao) { veio = g })
			q := quem(s.e.tenant, s.e.usuario)
			q.Papel = c.papel
			msg := s.respostaDoCaco(t, s.e, []string{c.leu})
			avaliar := func(certa string) {
				t.Helper()
				if _, err := av.AvaliarResposta(t.Context(), q, msg, -1, "", certa); err != nil {
					t.Fatal(err)
				}
			}
			avaliar(agoraDaJandira)
			var usuario, cliente pgtype.UUID
			if err := s.pool.QueryRow(t.Context(), `SELECT usuario_id, cliente_id FROM caco_memorias WHERE tenant_id = $1`, s.e.tenant).Scan(&usuario, &cliente); err != nil {
				t.Fatal(err)
			}
			if doCliente := cliente == jandira; doCliente != (c.dono == "cliente") || usuario.Valid == doCliente {
				t.Errorf("a correção ficou com a pessoa %v e o cliente %v, quer %s", usuario, cliente, c.dono)
			}
			if avaliar("o prazo interno é de 5 dias"); veio.Resposta == "" || veio.RespostaDada != "" {
				t.Errorf("foi para a base %+v", veio)
			}
			p := db.PedidosAgenteInterno{TenantID: s.e.tenant, ConversaID: s.e.conversa, MensagemID: s.e.mensagem}
			if r := s.n.semCartaoDeCaso(t.Context(), p, saida{acao: &equipe.Acao{Tipo: ensino.TipoProporConhecimento, Resumo: "x"}}); r.acao != nil {
				t.Error("o cartão de ensinar saiu")
			}
		})
	}
}

// A fonte de uma área que a busca antecipada trouxe, sem ferramenta nenhuma no pedido, também prende: a memória fica com quem leu. No 👎 da
// equipe também; no da direção a correção é do cliente, sem o que o Caco respondeu (spec 115, item 17).
func TestMemoriaSolta_FonteDeAreaPrende(t *testing.T) {
	for nome, c := range map[string]struct {
		papel               sessao.Papel
		fonte               string
		lembrada, doPolegar string
		repeteOQueRespondeu bool
	}{
		"equipe, de área":   {sessao.Atendente, "Tabela.md", "pessoa", "pessoa", true},
		"equipe, de todos":  {sessao.Atendente, "Manual.md", "cliente", "cliente", true},
		"direção, de área":  {sessao.Admin, "Tabela.md", "pessoa", "cliente", false},
		"direção, de todos": {sessao.Admin, "Manual.md", "cliente", "cliente", true},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			q := quem(s.e.tenant, s.e.usuario)
			if q.Papel = c.papel; c.papel == sessao.Admin {
				s.promover(t)
			}
			s.mudar(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por, areas)
				VALUES ($1, 'Tabela.md', 'faq', 'x', 'a', $2, '{financeiro}'), ($1, 'Manual.md', 'faq', 'y', 'b', $2, '{}')`, s.e.tenant, s.e.usuario)
			jandira := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")
			antiga := s.guardarDoCliente(t, s.e.tenant, jandira, antesDaJandira)
			msg := s.respostaDoCaco(t, s.e, []string{})
			s.mudar(t, `INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, itens, fontes)
				VALUES ($1, $2, 'consultar_acervo', 'ok', 1, ARRAY[$3])`, s.e.tenant, s.e.usuario, c.fonte)
			s.pedirDizendo(t, dominioNenhum, "não, a Jandira Umbuzeiro é às 15h", iateste.Chamadas(pedeParaLembrar("x", "")),
				leuDasFalas("atualizar", agoraDaJandira, `,"id":"`+antiga.String()+`"`))
			donos := map[pgtype.UUID]string{jandira: "cliente"}
			if dono := s.dono(t, agoraDaJandira, donos); dono != c.lembrada {
				t.Errorf("a memória ficou com %s, quer %s", dono, c.lembrada)
			}
			if _, err := s.avaliacao(anotaNaBase(new(int))).AvaliarResposta(t.Context(), q, msg, -1, "", "a Jandira Umbuzeiro só pode às 16h"); err != nil {
				t.Fatal(err)
			}
			var correcao string
			s.scan(t, `SELECT texto FROM caco_memorias WHERE tenant_id = $1 AND tipo = 'correcao'`, &correcao, s.e.tenant)
			if dono := s.dono(t, correcao, donos); dono != c.doPolegar || strings.Contains(correcao, "eu disse") != c.repeteOQueRespondeu {
				t.Errorf("a correção ficou com %s, quer %s: %q", dono, c.doPolegar, correcao)
			}
		})
	}
}

// Spec 117, item 1: a direção dita a memória de um cliente e a busca que responde a própria fala traz uma fonte só dela: a memória é do
// cliente. A fonte lida antes da fala pode ter ditado o que ela disse, e a memória fica com ela.
func TestMemoriaSolta_BuscaDaPropriaFalaNaoPrende(t *testing.T) {
	for nome, lidaAntes := range map[string]bool{"na própria fala": false, "antes da fala": true} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			s.promover(t)
			s.mudar(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por, restrita_direcao)
				VALUES ($1, 'Ata.md', 'faq', 'x', 'a', $2, true)`, s.e.tenant, s.e.usuario)
			s.pedidoCom(t, s.e.mensagem, []string{})
			if lidaAntes {
				s.mudar(t, `INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, itens, fontes)
					VALUES ($1, $2, 'consultar_acervo', 'ok', 1, '{Ata.md}')`, s.e.tenant, s.e.usuario)
			} else {
				s.n.ComBase(baseCom(acervo.Trecho{Fonte: "Ata.md", Conteudo: "Decisões da direção"}))
			}
			jandira := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")
			s.pedirDizendoEm(t, 0, dominioNenhum, "lembra que a Jandira Umbuzeiro só pode às 15h", iateste.Chamadas(pedeParaLembrar("x", "")),
				leuDasFalas("lembrar", agoraDaJandira, `,"cliente":true`))
			if n := s.contar(t, `SELECT count(*) FROM consultas_agente_interno WHERE tenant_id = $1 AND 'Ata.md' = ANY (fontes)`, s.e.tenant); n != 1 {
				t.Fatalf("a fonte restrita foi lida %d vezes, quer 1", n)
			}
			quero := map[bool]string{false: "cliente", true: "pessoa"}[lidaAntes]
			if dono := s.dono(t, agoraDaJandira, map[pgtype.UUID]string{jandira: "cliente"}); dono != quero {
				t.Errorf("ficou com %s, quer %s", dono, quero)
			}
			for leitor, pediu := range map[pgtype.UUID]bool{s.e.usuario: true, s.e.outro: false} { // só a de quem pediu diz que foi pedida
				ms, err := memoriasDoContexto(t.Context(), s.pool, quem(s.e.tenant, leitor), jandira, "", memoriasNoContexto)
				if veio := err == nil && len(ms) == 1; veio != (pediu || !lidaAntes) || veio && strings.Contains(blocoDeMemorias(ms), "cliente Jandira Umbuzeiro, a pedido de quem pergunta,") != (pediu && !lidaAntes) {
					t.Errorf("quem pediu = %v recebe %+v, %v", pediu, ms, err)
				}
			}
		})
	}
}

// As ferramentas seguem a mesma regra: as que responderam a última fala não a ditaram; as de antes prendem, e o pedido de antes ainda sem
// resposta também, porque não se sabe o que ele já mostrou. Na proposta e na correção, que saem da resposta, conta tudo.
func TestMemoriaSolta_FerramentaDaPropriaFalaNaoPrende(t *testing.T) {
	leu := []string{"consultar_recebimentos"}
	for nome, c := range map[string]struct {
		antes, propria  []string
		aberto          bool
		conta           ateOnde
		memoriaNaPessoa bool
	}{
		"na própria fala":           {nil, leu, false, antesDaFala, false},
		"antes da fala":             {leu, nil, false, antesDaFala, true},
		"antes, ainda sem resposta": {nil, nil, true, antesDaFala, true},
		"correção da resposta":      {nil, leu, false, comAResposta, true},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			s.pedidoCom(t, s.e.mensagem, append([]string{}, c.antes...))
			if c.aberto {
				s.mudar(t, `UPDATE pedidos_agente_interno SET resultado = NULL WHERE mensagem_id = $1`, s.e.mensagem)
			}
			fala := s.falar(t, false, 2, "a Jandira Umbuzeiro só pode às 15h")
			s.pedidoCom(t, fala, append([]string{}, c.propria...))
			resposta := s.falar(t, true, 3, "ok")
			q := quem(s.e.tenant, s.e.usuario)
			q.Papel = sessao.Admin
			if fica, err := leuSoDaDirecao(t.Context(), s.pool, q, s.e.conversa, resposta, nil, c.conta); err != nil || fica != c.memoriaNaPessoa {
				t.Errorf("fica com a pessoa = %v, %v; quer %v", fica, err, c.memoriaNaPessoa)
			}
		})
	}
}

// O 👎 com a resposta certa põe a correção no lugar da memória do cliente que a resposta repetiu; na dúvida não mexe, e o 👍 devolve a antiga.
func TestMemoriaSolta_PolegarTrocaAAntiga(t *testing.T) {
	const naQuinta = "Jandira Umbuzeiro só pode na quinta"
	for nome, c := range map[string]struct {
		disse, certa string
		outra        string
		troca        bool
	}{
		"repetiu a memória":             {"Como combinado em 12/12/2026, a Jandira só pode às 14 horas.", "às 15 horas", "", true},
		"trouxe duas":                   {"A Jandira só pode às 14h, na quinta.", "às 15h", naQuinta, false},
		"trouxe uma das duas":           {"A Jandira só pode às 14h.", "ela só pode às 15h", naQuinta, true},
		"não a trouxe":                  {"Não encontrei o horário dela.", "às 15h", "", false},
		"corrige outra parte":           {"A Jandira só pode às 14h e o recurso vence em 8 dias.", "o recurso vence em 10 dias", "", false},
		"curta, de outra frase":         {"A Jandira só pode às 14h. A audiência dela é em 10/02.", "não, é 12/03", "", false},
		"uma palavra sozinha não prova": {"A Jandira ficou viúva.", "é casada", "Jandira Umbuzeiro é viúva", false},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			jandira := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")
			antes := []string{antesDaJandira}
			if c.outra != "" {
				antes = append(antes, c.outra)
			}
			for _, texto := range antes {
				s.guardarDoCliente(t, s.e.tenant, jandira, texto)
			}
			msg := s.respostaDoCaco(t, s.e, []string{})
			s.mudar(t, `UPDATE chat_mensagens SET texto = $2 WHERE id = $1`, msg, c.disse)
			s.mudar(t, `UPDATE pedidos_agente_interno SET cliente_id = $2 WHERE mensagem_id = $1`, s.e.mensagem, jandira)
			avaliar := func(nota int16, certa string) (recebe []string, correcoes int) {
				t.Helper()
				if _, err := s.avaliacao(anotaNaBase(new(int))).AvaliarResposta(t.Context(), quem(s.e.tenant, s.e.usuario), msg, nota, "", certa); err != nil {
					t.Fatal(err)
				}
				ms, err := memoriasDoContexto(t.Context(), s.pool, quem(s.e.tenant, s.e.outro), jandira, "", memoriasNoContexto)
				if err != nil {
					t.Fatal(err)
				}
				for _, m := range ms {
					if m.Tipo == "correcao" {
						correcoes++
					} else {
						recebe = append(recebe, m.Texto)
					}
				}
				slices.Sort(recebe)
				return recebe, correcoes
			}
			slices.Sort(antes)
			quer := slices.DeleteFunc(slices.Clone(antes), func(m string) bool { return c.troca && m == antesDaJandira })
			for range 2 { // corrigir de novo troca a correção, não a memória que voltou
				if recebe, correcoes := avaliar(-1, c.certa); !slices.Equal(recebe, quer) || correcoes != 1 {
					t.Errorf("depois do 👎 o colega recebe %q e %d correções; quer %q e 1", recebe, correcoes, quer)
				}
			}
			if recebe, correcoes := avaliar(1, ""); !slices.Equal(recebe, antes) || correcoes != 0 {
				t.Errorf("depois do 👍 o colega recebe %q e %d correções; quer %q", recebe, correcoes, antes)
			}
		})
	}
}

// Nome escrito errado aqui prenderia à toa sem ninguém ver.
func TestMemoriaSolta_SoFerramentaQueExiste(t *testing.T) {
	existe := map[string]bool{acervo.VerHistoricoDoCliente.Nome: true, acervo.VerTarefaClickUp.Nome: true, analise.VerOperacao.Nome: true}
	for _, f := range slices.Concat(tarefas.FerramentasDaConversa, tarefas.FerramentasDeProposta) {
		existe[f.Nome] = true
	}
	for f := range soTarefaPrivada {
		if !existe[f] {
			t.Errorf("%s não é ferramenta do Caco", f)
		}
	}
}
