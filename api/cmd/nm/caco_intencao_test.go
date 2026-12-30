package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	mcpleis "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// embedderPorNome põe em cada direção o texto que cita beta ou gama; o resto não se parece com nenhum dos dois.
type embedderPorNome struct{ chamadas atomic.Int32 }

func (e *embedderPorNome) Embedar(_ context.Context, textos []string) (embedding.Resultado, error) {
	e.chamadas.Add(1)
	r := embedding.Resultado{}
	for _, t := range textos {
		v, t := make([]float32, embedding.Dimensoes), strings.ToLower(t)
		switch {
		case strings.Contains(t, "beta"):
			v[0] = 1
		case strings.Contains(t, "gama"):
			v[1] = 1
		default:
			v[2] = 1
		}
		r.Vetores = append(r.Vetores, v)
	}
	return r, nil
}

// cacoComBase é o Caco com a base de verdade no acervo e nas outras áreas, e o embedder para contar as buscas.
type cacoComBase struct {
	d        dependencias
	embedder *embedderPorNome
}

// perguntaGravada grava as falas numa conversa nova (a pessoa começa e termina, alternando com o Caco) e devolve o evento da última.
func perguntaGravada(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, falas ...string) eventos.Recebido {
	t.Helper()
	var conversa, mensagem pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por) VALUES ($1, 'agente', 'Caco', $2) RETURNING id)
		INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) SELECT $1, id, $2 FROM c RETURNING conversa_id`,
		quem.TenantID, quem.UsuarioID).Scan(&conversa); err != nil {
		t.Fatal(err)
	}
	for i, f := range falas {
		autor := quem.UsuarioID
		if i%2 == 1 {
			autor = pgtype.UUID{}
		}
		if err := pool.QueryRow(t.Context(), `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, do_agente, texto)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, quem.TenantID, conversa, autor, i%2 == 1, f).Scan(&mensagem); err != nil {
			t.Fatal(err)
		}
	}
	return eventos.Recebido{TenantID: quem.TenantID, ID: mensagem, Nome: chat.EventoPerguntaAoAgente,
		Dados: eventos.Dados{"conversaId": conversa.String(), "mensagemId": mensagem.String(), "usuarioId": quem.UsuarioID.String()}}
}

// conversar grava as falas, responde a última com o JSON do classificador e devolve o que o modelo da área recebeu e
// quantos embeddings a pergunta custou.
func (c cacoComBase) conversar(t *testing.T, quem sessao.Identidade, classificacao string, falas ...string) (pedido string, embeddings int32) {
	t.Helper()
	pool := c.d.pool
	modelo := iateste.Novo(iateste.Texto(classificacao), iateste.Texto("ok"), iateste.Texto("ok"))
	naBase := semCorrecaoPrivada(pool, c.d.m.base.BuscarComDocumentos)
	n := orquestrador.NovoInterno(pool, modelo, orquestrador.Teto{Estourado: func(context.Context, pgtype.UUID) bool { return false }},
		orquestrador.Agentes{Financeiro: financas.New(pool, nil, modelo), Acervo: acervoDeQuem{acervo.New(buscaHibrida(pool, c.d.m, nil, nil, naBase), modelo)}},
		orquestrador.Pessoas{Identidade: func(context.Context, pgtype.UUID, pgtype.UUID) (sessao.Identidade, error) { return quem, nil }}).
		ComBase(baseInstitucional(pool, c.d.m.base))
	antes := c.embedder.chamadas.Load()
	if err := n.Responder(t.Context(), perguntaGravada(t, pool, quem, falas...)); err != nil {
		t.Fatal(err)
	}
	ps := modelo.Pedidos()
	if len(ps) < 2 {
		t.Fatalf("chamadas ao modelo = %d", len(ps))
	}
	return ps[1].Estavel + ps[1].Volatil, c.embedder.chamadas.Load() - antes
}

// Spec 104: "e o outro?" chega ao modelo com o material do assunto da conversa, no acervo e fora dele, só com o que quem
// pergunta vê; sem reformulação, ou com lixo nela, fica a busca da pergunta como veio.
func TestCaco_EntendeAContinuacao(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := escritorioDoClickUp(t, pool)
	admin := sessao.Identidade{TenantID: tenant, UsuarioID: ana, Papel: sessao.Admin}
	e := &embedderPorNome{}
	c := cacoComBase{embedder: e, d: dependencias{pool: pool, m: modulos{base: materialIndexado(t, pool, e, admin, map[string]string{
		"CACO-Beta.md": "", "CACO-Gama.md": "", "CACO-Beta-Direção.md": "restrita_direcao = true"})}}}
	pessoa := atendente(t, pool, tenant)
	conversa := []string{"quanto custa o gama?", "Custa o que está na tabela.", "e o outro?"}
	const inteira = `"continua": true, "buscas": ["quanto custa o beta?", "preço do beta"]`
	for _, caso := range []struct {
		nome, campos string
		quem         sessao.Identidade
		falas        []string
		ve           string
		embeddings   int32 // o acervo e a base buscam a pergunta; a reformulação soma um, só na área que responde
	}{
		{"continuação", inteira, pessoa, conversa, "CACO-Beta.md", 3},
		{"continuação, direção", inteira, admin, conversa, "CACO-Beta.md CACO-Beta-Direção.md", 3},
		{"a original fica", inteira, pessoa, []string{"quanto custa o gama?"}, "CACO-Gama.md CACO-Beta.md", 3},
		{"sem o campo", `"x": 0`, pessoa, conversa, "", 2},
		{"saudação", `"continua": false, "buscas": []`, pessoa, []string{"bom dia"}, "", 2},
		{"tipo errado", `"buscas": {"a": "beta"}`, pessoa, conversa, "", 2},
		{"JSON quebrado", `"buscas": ["o "beta" custa?"]`, pessoa, conversa, "", 2},
	} {
		for _, dominio := range []string{"nenhum", "financeiro", "acervo"} {
			pedido, n := c.conversar(t, caso.quem, `{"dominio": "`+dominio+`", "confianca": 0.9, `+caso.campos+`}`, caso.falas...)
			for _, fonte := range []string{"CACO-Beta.md", "CACO-Beta-Direção.md", "CACO-Gama.md"} {
				quer := 0
				if strings.Contains(caso.ve, fonte) {
					quer = 1
				}
				if tem := strings.Count(pedido, "Serviço Alfa, segundo "+fonte); tem != quer {
					t.Errorf("%s em %s: %s aparece %d vezes, quero %d", caso.nome, dominio, fonte, tem, quer)
				}
			}
			if strings.Contains(pedido, "segredo123") {
				t.Errorf("%s em %s: credencial no pedido", caso.nome, dominio)
			}
			// A busca adiantada que a área não usa é cancelada, às vezes antes do embedding dela; na pergunta sem área, a do acervo
			// também recebe a reformulação (spec 113, item 4).
			maximo := caso.embeddings
			if dominio == "nenhum" && caso.embeddings > 2 {
				maximo++
			}
			if n > maximo || n < caso.embeddings-1 {
				t.Errorf("%s em %s: %d embeddings, quero de %d a %d", caso.nome, dominio, n, caso.embeddings-1, maximo)
			}
		}
	}
}

// tribunaisFalsos é o servidor de jurisprudência que guarda as consultas que recebeu.
func tribunaisFalsos(t *testing.T, consultas *[]string) *mcpleis.Cliente {
	t.Helper()
	var mu sync.Mutex
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Method string
			Params struct{ Arguments struct{ Query string } }
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		if m.Method != "tools/call" {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
			return
		}
		mu.Lock()
		defer mu.Unlock()
		*consultas = append(*consultas, m.Params.Arguments.Query)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"ementa"}]}}`))
	}))
	t.Cleanup(s.Close)
	return mcpleis.Novo(s.URL, s.Client())
}

func semBase(context.Context, pgtype.UUID, pgtype.UUID, string, int) (conhecimento.Resultado, error) {
	return conhecimento.Resultado{}, nil
}

// Spec 104: a jurisprudência recebe a pergunta completa, numa chamada só.
func TestBuscaHibrida_JurisprudenciaComAPerguntaCompleta(t *testing.T) {
	var consultas []string
	buscar := buscaHibrida(testebanco.Pool(t), modulos{}, nil, tribunaisFalsos(t, &consultas), semBase)
	ctx, r := conhecimento.ComReformulacao(t.Context(), true)
	const inteira = "qual a jurisprudência sobre atraso de voo?"
	go r.Entregar(inteira, "", []string{inteira})
	if ts, err := buscar(ctx, pgtype.UUID{}, pgtype.UUID{}, "", "e a jurisprudência?"); err != nil || len(ts) != 1 {
		t.Fatalf("trechos = %v (%v)", ts, err)
	}
	if len(consultas) != 1 || consultas[0] != "atraso voo" {
		t.Errorf("consultas = %q, quero uma, com o tema da pergunta completa", consultas)
	}
}

// Spec 116, item 26: a hipótese comprida vai ao tribunal pelo tema curto que o classificador tirou dela, sem a cliente de quem se falava antes;
// sem esse tema não sai, e o registro não diz que ela trazia dado do escritório.
func TestBuscaHibrida_JurisprudenciaDaHipoteseComprida(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH e AS (INSERT INTO tenants (nome) VALUES ('Escritório 116') RETURNING id)
		INSERT INTO clientes (tenant_id, nome) SELECT id, 'Conceição Quixabeira' FROM e RETURNING tenant_id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	const hipotese = "imagina que uma pessoa comprou um apartamento na planta, a construtora atrasou a entrega quase um ano e nesse tempo ela continuou " +
		"pagando aluguel e juros de obra para o banco, sem ninguém dar previsão nenhuma. qual é a jurisprudência do STJ sobre isso?"
	for tema, quer := range map[string]string{
		"atraso na entrega de imóvel na planta da Conceição Quixabeira": "atraso entrega imóvel planta",
		"": "",
	} {
		var consultas, motivos []string
		buscar := buscaHibrida(pool, modulos{}, nil, tribunaisFalsos(t, &consultas), semBase)
		ctx, r := conhecimento.ComReformulacao(equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { motivos = append(motivos, r.Motivo) }), false)
		go r.Entregar("", tema, nil)
		ts, err := buscar(ctx, tenant, pgtype.UUID{}, "", hipotese)
		if err != nil || len(ts) != 1 {
			t.Fatalf("tema %q: trechos = %+v (%v)", tema, ts, err)
		}
		if quer != "" && (ts[0].Aviso || len(consultas) != 1 || consultas[0] != quer) {
			t.Errorf("tema %q: aviso = %v, consultas = %q, quer %q", tema, ts[0].Aviso, consultas, quer)
		}
		if quer == "" && (!ts[0].Aviso || len(consultas) != 0 || len(motivos) != 1 || motivos[0] != minutas.TemaSemAssunto) {
			t.Errorf("sem tema: aviso = %v, consultas = %q, motivos = %q", ts[0].Aviso, consultas, motivos)
		}
	}
}

// Spec 113, item 1: a busca do acervo, a mesma no chat e na voz, manda aos tribunais só o tema, sem a cliente cadastrada; sem tema que
// sobre, não consulta e volta o aviso. Spec 115, item 12a: o tema que saiu fica no banco, e a recusa, sem texto.
func TestBuscaHibrida_JurisprudenciaSoComOTema(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH e AS (INSERT INTO tenants (nome) VALUES ('Escritório 113') RETURNING id)
		INSERT INTO clientes (tenant_id, nome) SELECT id, 'Conceição Quixabeira' FROM e RETURNING tenant_id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	var consultas []string
	buscar := buscaHibrida(pool, modulos{}, nil, tribunaisFalsos(t, &consultas), semBase)
	gravar := orquestrador.GravarRegistro(pool)
	ctx := equipe.ComRegistro(t.Context(), func(ctx context.Context, r equipe.Registro) { gravar(ctx, sessao.Identidade{TenantID: tenant}, r) })
	ts, err := buscar(ctx, tenant, pgtype.UUID{}, "", "jurisprudência sobre atraso de voo da conceicao quixabeira")
	if err != nil || len(ts) != 1 || ts[0].Aviso || len(consultas) != 1 || consultas[0] != "atraso voo" {
		t.Fatalf("trechos = %+v (%v), consultas = %q", ts, err, consultas)
	}
	ts, err = buscar(ctx, tenant, pgtype.UUID{}, "", "julgado da conceicao quixabeira")
	if err != nil || len(ts) != 1 || !ts[0].Aviso || ts[0].Conteudo != avisoSemTema || len(consultas) != 1 {
		t.Fatalf("trechos = %+v (%v), consultas = %q", ts, err, consultas)
	}
	var gravado string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(ferramenta || ' ' || resultado || ' ' || coalesce(parametros #>> '{argumentos,query}', parametros::text, 'nada'), '; '
		ORDER BY criada_em, id) FROM consultas_agente_interno WHERE tenant_id = $1`, tenant).Scan(&gravado); err != nil {
		t.Fatal(err)
	}
	if quer := "buscar_jurisprudencia ok " + consultas[0] + "; buscar_jurisprudencia recusada nada"; gravado != quer {
		t.Errorf("registro = %q, quer %q", gravado, quer)
	}
}
