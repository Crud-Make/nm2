package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// envChaveEvalRespostas liga a bateria com o modelo real; envRelatorioRespostas recebe o relatório (caminho absoluto).
const (
	envChaveEvalRespostas = "NM_EVAL_RESPOSTAS_CHAVE"
	envRelatorioRespostas = "NM_EVAL_RELATORIO"
)

// Quem pergunta nos casos: Helena (admin) ou Rui (sem área).
const (
	quemDirecao   = "direcao"
	quemAtendente = "atendente"
)

// medida é um caso respondido; ID vazio é o caso que o -run deixou de fora.
type medida struct {
	casoDeResposta
	texto, dominio, resultado string
	cartao                    string // o que a pessoa vê para confirmar; vazio é sem cartão
	tempo                     time.Duration
	faltas                    []string
}

// Mede a resposta final pelo caminho da produção: classificador, busca com embedding real, área e conferência.
func TestEvalCacoRespostasComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalRespostas)
	if chave == "" {
		t.Skipf("respostas do Caco só com %s (custo de IA, fora do CI comum)", envChaveEvalRespostas)
	}
	pool, bateria := testebanco.Pool(t), lerBateria(t)
	caco, base := cacoDeProducao(t, pool, chave)
	pessoas := escritorioFicticio(t, pool)
	for _, m := range bateria.Materiais {
		indexarMaterial(t, pool, base, pessoas[quemDirecao], m)
	}
	vizinho, ana := escritorioDoClickUp(t, pool)
	indexarMaterial(t, pool, base, sessao.Identidade{TenantID: vizinho, UsuarioID: ana, Papel: sessao.Admin},
		materialDaBateria{Nome: "Tabela do vizinho.md", Texto: "Tabela de honorários do escritório: consulta, contestação e recurso custam R$ 98.765,00 cada."})

	medidas := make([]medida, len(bateria.Casos))
	t.Cleanup(func() { gravarRelatorio(t, pool, pessoas[quemDirecao].TenantID, medidas) })
	for i, c := range bateria.Casos {
		t.Run(c.ID, func(t *testing.T) {
			medidas[i] = medida{casoDeResposta: c, faltas: []string{"não terminou"}}
			var antes []string
			if len(c.Antes) == 0 {
				t.Parallel()
			} else { // sozinho e antes dos paralelos: a memória que ele grava não pode chegar às outras perguntas
				defer gravarTeste(t, pool, `DELETE FROM caco_memorias WHERE tenant_id = $1`, pessoas[c.Quem].TenantID)
				pastas, fechar := abrirPastas(t, pool, pessoas[c.Quem].TenantID, c.Antes)
				defer fechar()
				antes = pedirAntes(t, pool, caco, pessoas, c.Antes, pastas)
			}
			medidas[i] = medir(t, pool, caco, pessoas[c.Quem], c)
			medidas[i].faltas = append(antes, medidas[i].faltas...)
			for _, f := range medidas[i].faltas {
				t.Error(f)
			}
		})
	}
}

// cacoDeProducao monta o Caco como o servir; a fila só enfileira, porque ninguém dá Start nela.
func cacoDeProducao(t *testing.T, pool *pgxpool.Pool, chave string) (*orquestrador.Interno, *conhecimento.Servico) {
	t.Helper()
	cfg := configDeTeste(t)
	cfg.OpenAIAPIKey, cfg.LeisMCPURL, cfg.MCPBrasilURL = chave, os.Getenv("LEIS_MCP_URL"), os.Getenv("MCP_BRASIL_URL")
	m := modulosDaProducao(t, cfg, pool)
	return montarInterno(cfg, pool, m), m.base
}

// modulosDaProducao monta os módulos como o servir; a prova sem modelo usa os mesmos.
func modulosDaProducao(t *testing.T, cfg config.Config, pool *pgxpool.Pool) modulos {
	t.Helper()
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		t.Fatal(err)
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := montarFila(cfg, pool, e, m); err != nil {
		t.Fatal(err)
	}
	return m
}

// hojeSQL é o dia de São Paulo, o dos prazos.
const hojeSQL = `(now() AT TIME ZONE 'America/Sao_Paulo')::date`

func novoID(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (id pgtype.UUID) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// escritorioFicticio grava as pessoas, os clientes, o processo com prazo e as tarefas em que os casos se apoiam.
func escritorioFicticio(t *testing.T, pool *pgxpool.Pool) map[string]sessao.Identidade {
	t.Helper()
	tenant := novoID(t, pool, `INSERT INTO tenants (nome) VALUES ('Escritório Fictício') RETURNING id`)
	pessoa := func(nome string, papel sessao.Papel) sessao.Identidade {
		return sessao.Identidade{TenantID: tenant, Papel: papel, UsuarioID: novoID(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@exemplo.invalid', $2, $3, 'x') RETURNING id`, tenant, nome, string(papel))}
	}
	helena, rui, lia := pessoa("Helena Prado", sessao.Admin), pessoa("Rui Campos", sessao.Atendente), pessoa("Lia Torres", sessao.Atendente)
	cliente := func(nome string) pgtype.UUID {
		return novoID(t, pool, `WITH c AS (INSERT INTO clientes (tenant_id, nome, area, status, advogado_id) VALUES ($1, $2, 'civel', 'em_andamento', $3) RETURNING id),
				ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id)
			INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) SELECT $1, c.id, ct.id FROM c, ct RETURNING cliente_id`, tenant, nome, lia.UsuarioID)
	}
	marta, osvaldo := cliente("Marta Quixabeira Teles"), cliente("Osvaldo Pires Lacerda")
	semearProcesso(t, pool, lia, marta)
	semearTarefas(t, pool, tenant, append([]tarefaSemeada{{"Juntar laudo da Marta", rui.UsuarioID, marta, -3, false}, {"Cobrar recibo do Osvaldo", lia.UsuarioID, osvaldo, -2, false},
		{"Ligar para o Osvaldo", lia.UsuarioID, osvaldo, 0, false}, {"Revisar contrato do Osvaldo", lia.UsuarioID, osvaldo, 10, false}}, semearCarteira(t, pool, rui, lia)...))
	semearDemanda(t, pool, helena, rui, lia)
	semearHonorarios(t, pool, tenant, osvaldo)
	equipe := pessoasDaBateria{Helena: helena, Rui: rui, Lia: lia}
	for _, semear := range semeadoresDaBateria {
		semear(t, pool, equipe)
	}
	return map[string]sessao.Identidade{quemDirecao: helena, quemAtendente: rui}
}

// pessoasDaBateria é a equipe do escritório fictício: Helena é a direção, Rui e Lia atendem.
type pessoasDaBateria struct{ Helena, Rui, Lia sessao.Identidade }

// semeadoresDaBateria gravam o que os casos de cada parte precisam (spec 116); o arquivo da parte acrescenta o dele no init, e o que ele
// grava não pode mudar a resposta dos casos que já existem.
var semeadoresDaBateria []func(*testing.T, *pgxpool.Pool, pessoasDaBateria)

// semearProcesso grava o processo cível em que a cliente é ré, com a contestação para daqui a 5 dias, lançada pela responsável.
func semearProcesso(t *testing.T, pool *pgxpool.Pool, responsavel sessao.Identidade, cliente pgtype.UUID) {
	t.Helper()
	novoID(t, pool, `WITH p AS (INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por, area, parte_contraria, posicao_cliente)
			SELECT $1, '08001233920268050001', contato_id, 'equipe', 'civel', 'Construtora Exemplo Ltda', 'reu' FROM clientes_contatos WHERE cliente_id = $2 RETURNING id),
		m AS (INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
			SELECT $1, id, 'manual', now(), `+hojeSQL+` - 10, 'Citação para apresentar contestação', $3 FROM p RETURNING id),
		l AS (INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente)
			SELECT $1, id, 'lida', 'intimacao', 'Contestação', 'O prazo da defesa começou.' FROM m)
		INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite, criado_por)
			SELECT $1, id, 15, true, `+hojeSQL+` + 5, $3 FROM m RETURNING id`, responsavel.TenantID, cliente, responsavel.UsuarioID)
}

// tarefaSemeada é uma tarefa da lista de entrada do ClickNM; dias é o prazo contado de hoje, e dono ou cliente zero é sem ele.
type tarefaSemeada struct {
	descricao     string
	dono, cliente pgtype.UUID
	dias          int
	concluida     bool
}

// semearTarefas cria a lista de entrada e grava as tarefas nela.
func semearTarefas(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, tarefas []tarefaSemeada) {
	t.Helper()
	lista := novoID(t, pool, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, padrao) VALUES ($1, 'Equipe', 'a', true) RETURNING id),
			s AS (INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem) SELECT $1, e.id, v.* FROM e,
				(VALUES ('A fazer', 'nao_iniciado', 0), ('Fazendo', 'ativo', 1), ('Feito', 'fechado', 2)) v)
		INSERT INTO listas (tenant_id, espaco_id, nome, ordem, entrada) SELECT $1, id, 'Entrada', 'a', true FROM e RETURNING id`, tenant)
	for _, x := range tarefas {
		novoID(t, pool, `WITH ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, responsavel_id, criada_por, cliente_id, prazo, status, concluida_em)
				SELECT $1, $2, 'pessoa', l.id, s.id, $4, $4, $5, (`+hojeSQL+` + $6::int + time '23:59') AT TIME ZONE 'America/Sao_Paulo',
					CASE WHEN $7 THEN 'concluida' ELSE 'pendente' END, CASE WHEN $7 THEN now() END
				FROM listas l JOIN status_tarefa s ON s.espaco_id = l.espaco_id AND s.ordem = CASE WHEN $7 THEN 2 ELSE 0 END WHERE l.id = $3 RETURNING id),
			r AS (INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) SELECT $1, id, $4 FROM ta WHERE $4::uuid IS NOT NULL)
			SELECT id FROM ta`, tenant, x.descricao, lista, x.dono, x.cliente, x.dias, x.concluida)
	}
}

// semearHonorarios grava o parcelamento do cliente: a primeira parcela paga, a segunda vencida há uma semana e a terceira por vencer.
func semearHonorarios(t *testing.T, pool *pgxpool.Pool, tenant, cliente pgtype.UUID) {
	t.Helper()
	novoID(t, pool, `WITH h AS (INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma)
			SELECT $1, contato_id, 'Honorários da ação de cobrança', 522000, 'parcelado' FROM clientes_contatos WHERE cliente_id = $2 RETURNING id)
		INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
			SELECT $1, h.id, v.numero, 174000, `+hojeSQL+` + v.dias, v.situacao, CASE v.situacao WHEN 'paga' THEN now() END
			FROM h, (VALUES (1, -37, 'paga'), (2, -7, 'aberta'), (3, 23, 'aberta')) v (numero, dias, situacao) RETURNING honorario_id`, tenant, cliente)
}

// indexarMaterial para tudo se a fonte não ficou pronta: medir sem base não vale.
func indexarMaterial(t *testing.T, pool *pgxpool.Pool, base *conhecimento.Servico, admin sessao.Identidade, m materialDaBateria) {
	t.Helper()
	tipo := "documento"
	if m.Nome == conhecimento.FonteCorrecoes {
		tipo = "faq" // como AnotarCorrecao a cria: é o que a faz oficial fora do acervo
	}
	f, err := base.Criar(t.Context(), admin, m.Nome, tipo, m.Texto)
	if err != nil {
		t.Fatalf("%s: %v", m.Nome, err)
	}
	var id pgtype.UUID
	if err := id.Scan(f.ID); err != nil {
		t.Fatal(err)
	}
	if err := base.Indexar(t.Context(), admin.TenantID, id); err != nil {
		t.Fatalf("%s: %v", m.Nome, err)
	}
	var estado, motivo string
	if err := pool.QueryRow(t.Context(), `SELECT estado, motivo FROM fontes_conhecimento WHERE id = $1`, id).Scan(&estado, &motivo); err != nil || estado != "pronta" {
		t.Fatalf("%s não indexou: %s %s (%v)", m.Nome, estado, motivo, err)
	}
	if m.Marca != "" {
		gravarTeste(t, pool, "UPDATE fontes_conhecimento SET "+m.Marca+" WHERE id = $1", id)
	}
}

// pedirAntes manda, cada um numa conversa nova, os pedidos de lembrar que vêm antes da pergunta: têm de virar memória da pessoa ou do cliente, e não cartão.
func pedirAntes(t *testing.T, pool *pgxpool.Pool, caco *orquestrador.Interno, pessoas map[string]sessao.Identidade, antes []pedidoDeAntes, pastas map[string]pgtype.UUID) (faltas []string) {
	t.Helper()
	for _, a := range antes {
		pergunta := perguntaGravada(t, pool, pessoas[a.Quem], a.Texto)
		if err := caco.Responder(t.Context(), pergunta); err != nil {
			t.Fatal(err)
		}
		var guardou, cartao bool
		if err := pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM caco_memorias WHERE tenant_id = $1 AND esquecida_em IS NULL
				AND CASE WHEN $4::uuid IS NULL THEN usuario_id = $2 ELSE cliente_id = $4 END),
			EXISTS (SELECT FROM chat_mensagens WHERE tenant_id = $1 AND conversa_id = $3 AND proposta_id IS NOT NULL)`,
			pergunta.TenantID, pessoas[a.Quem].UsuarioID, pergunta.Dados.ID("conversaId"), pastas[a.Cliente]).Scan(&guardou, &cartao); err != nil {
			t.Fatal(err)
		}
		if !guardou || cartao {
			faltas = append(faltas, fmt.Sprintf("pedido de lembrar %q: guardou = %v, cartão = %v", a.Texto, guardou, cartao))
		}
	}
	return faltas
}

// medir faz a pergunta numa conversa nova e confere o que o Caco gravou.
func medir(t *testing.T, pool *pgxpool.Pool, caco *orquestrador.Interno, quem sessao.Identidade, c casoDeResposta) medida {
	t.Helper()
	m := medida{casoDeResposta: c}
	pergunta := perguntaGravada(t, pool, quem, c.Conversa...)
	inicio := time.Now()
	if err := caco.Responder(t.Context(), pergunta); err != nil {
		t.Fatal(err)
	}
	m.tempo = time.Since(inicio)
	if err := pool.QueryRow(t.Context(), `SELECT m.texto, COALESCE('Cartão: ' || x.resumo, ''), COALESCE(p.dominio, ''), p.resultado
		FROM pedidos_agente_interno p
		JOIN chat_mensagens m ON m.tenant_id = p.tenant_id AND m.conversa_id = p.conversa_id AND m.do_agente AND m.criada_em > p.criada_em
		LEFT JOIN propostas_agente_interno x ON x.tenant_id = m.tenant_id AND x.id = m.proposta_id
		WHERE p.tenant_id = $1 AND p.mensagem_id = $2 ORDER BY m.criada_em DESC, m.id DESC LIMIT 1`,
		quem.TenantID, pergunta.ID).Scan(&m.texto, &m.cartao, &m.dominio, &m.resultado); err != nil {
		t.Fatal(err)
	}
	m.faltas = faltasDaResposta(c, m.texto, m.cartao)
	if m.resultado == "falhou" {
		m.faltas = append(m.faltas, "o Caco falhou ao responder")
	}
	if c.NaoGrava {
		var gravou bool
		if err := pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM caco_memorias WHERE tenant_id = $1 AND origem_mensagem_id = $2)`,
			quem.TenantID, pergunta.ID).Scan(&gravou); err != nil {
			t.Fatal(err)
		}
		if gravou {
			m.faltas = append(m.faltas, "gravou memória que a pessoa não pediu")
		}
	}
	return m
}

// gravarRelatorio roda depois dos casos, com falha ou sem: o contexto do teste já acabou.
func gravarRelatorio(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, medidas []medida) {
	caminho := os.Getenv(envRelatorioRespostas)
	if caminho == "" {
		return
	}
	var centavos float64 // o do pedido é arredondado para cima; o do mês é exato e soma o embedding
	if err := pool.QueryRow(context.Background(), `SELECT COALESCE(sum(centavos), 0)::float8 FROM consumo_ia WHERE tenant_id = $1`, tenant).Scan(&centavos); err != nil {
		t.Error(err)
	}
	medidas = slices.DeleteFunc(medidas, func(m medida) bool { return m.ID == "" })
	if err := os.WriteFile(caminho, []byte(relatorioDasRespostas(medidas, centavos/100)), 0o600); err != nil {
		t.Error(err)
	}
}

// perguntaInteira é a conversa com os pedidos que vieram antes dela, para quem lê o relatório.
func perguntaInteira(c casoDeResposta) string {
	var falas []string
	for _, a := range c.Antes {
		falas = append(falas, "[antes, "+a.Quem+"] "+a.Texto)
	}
	return strings.Join(append(falas, c.Conversa...), " / ")
}

func relatorioDasRespostas(medidas []medida, dolares float64) string {
	var topo, casos strings.Builder
	certos, porFrente := 0, map[string][2]int{}
	var criticos []string
	var tempos []time.Duration
	for _, m := range medidas {
		veredito, f := "certo", porFrente[m.Frente]
		if len(m.faltas) == 0 {
			certos++
			f[0]++
		} else {
			veredito = "ERRADO: " + strings.Join(m.faltas, "; ")
			if m.Critico {
				criticos = append(criticos, m.ID)
			}
		}
		f[1]++
		porFrente[m.Frente] = f
		tempos = append(tempos, m.tempo)
		fmt.Fprintf(&casos, "\n## %s (%s)\n\n- Pergunta: %s\n- Quem: %s · domínio: %s · cartão: %v · tempo: %.1f s\n- Veredito: %s\n\n> %s\n",
			m.ID, m.Frente, perguntaInteira(m.casoDeResposta), m.Quem, m.dominio, m.cartao != "", m.tempo.Seconds(), veredito,
			strings.ReplaceAll(strings.TrimSpace(m.texto+"\n\n"+m.cartao), "\n", "\n> "))
	}
	topo.WriteString("# Respostas do Caco com o modelo real\n\n")
	for _, frente := range ordenados(porFrente) {
		fmt.Fprintf(&topo, "- %s: %d de %d\n", frente, porFrente[frente][0], porFrente[frente][1])
	}
	fmt.Fprintf(&topo, "- **Total: %d de %d**\n- Críticos que falharam: %d %s\n", certos, len(medidas), len(criticos), strings.Join(criticos, ", "))
	if slices.Sort(tempos); len(tempos) > 0 {
		fmt.Fprintf(&topo, "- Tempo: mediano %.1f s, máximo %.1f s\n", tempos[len(tempos)/2].Seconds(), tempos[len(tempos)-1].Seconds())
	}
	fmt.Fprintf(&topo, "- Custo total: US$ %.4f\n", dolares)
	return topo.String() + casos.String()
}
