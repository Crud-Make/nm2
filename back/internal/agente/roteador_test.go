package agente

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

const instrucoesTrabalhista = "Você é o agente trabalhista do escritório."

// criarAgente grava um agente criado ligado, com a versão 1 publicada e atendendo todos os números.
func (c *cenario) criarAgente(t *testing.T, nome, instrucoes string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `
		WITH ids AS MATERIALIZED (SELECT uuidv7() AS a, uuidv7() AS v),
		ag AS (INSERT INTO agentes (id, tenant_id, papel, versao_publicada_id, nome, assunto, exemplos, ligado)
		       SELECT a, $1, 'criado', v, $2, 'demissão e verbas', ARRAY['fui demitido', 'quero minhas verbas', 'rescisão'], true
		       FROM ids RETURNING id),
		ve AS (INSERT INTO versoes_agente (id, tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, publicada_em)
		       SELECT v, $1, a, 1, 'publicada', $3, '{}', now() FROM ids)
		SELECT id FROM ag`, c.tenant, nome, instrucoes).Scan(&id)
	if err != nil {
		t.Fatalf("criar agente: %v", err)
	}
	return id
}

func (c *cenario) agenteDaConversa(t *testing.T, conv pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT agente_id FROM conversas WHERE tenant_id = $1 AND id = $2`, c.tenant, conv).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// escolhas lê o resultado e o agente de cada escolha da conversa, a mais antiga primeiro.
func (c *cenario) escolhas(t *testing.T, conv pgtype.UUID) []string {
	t.Helper()
	var rs []string
	err := c.pool.QueryRow(t.Context(), `SELECT coalesce(array_agg(resultado || ':' || coalesce(agente_id::text, '') ORDER BY criada_em), '{}')
		FROM escolhas_de_agente WHERE tenant_id = $1 AND conversa_id = $2`, c.tenant, conv).Scan(&rs)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func classificou(agente string, confianca float64) iateste.Passo {
	b, _ := json.Marshal(map[string]any{"agente": agente, "confianca": confianca})
	return iateste.Texto(string(b))
}

func nomesDasFerramentas(p ia.Pedido) []string {
	var ns []string
	for _, f := range p.Ferramentas {
		ns = append(ns, f.Nome)
	}
	return ns
}

// Cenário 9: sem agente criado ligado, o Atendimento geral responde e o classificador não é chamado.
func TestRoteador_SemCriadoNaoClassifica(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	desligado := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	c.exec(t, `UPDATE agentes SET ligado = false WHERE id = $1`, desligado)
	conv := c.receber(t, "5511900000901", "fui demitido")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if p := c.modelo.Pedidos(); p[0].Modelo != ia.ModeloConversa || slices.Contains(nomesDasFerramentas(p[0]), ferramentaTrocarAgente) ||
		strings.Contains(p[0].Estavel, instrucoesCriado) {
		t.Errorf("1º pedido = %s %v; queria o turno do geral sem classificar", p[0].Modelo, nomesDasFerramentas(p[0]))
	}
	if e := c.escolhas(t, conv); len(e) != 0 || c.agenteDaConversa(t, conv).Valid {
		t.Errorf("escolhas = %v; nada devia ser gravado", e)
	}
}

// Cenários 10, 12 e 13: confiança ≥ 0,6 gruda; o escolhido responde com as instruções dele, e a próxima mensagem
// vai direto para ele, sem classificar de novo.
func TestRoteador_EscolheGrudaEResponde(t *testing.T) {
	c := novoCenario(t, classificou("A1", 0.85), iateste.Chamadas(enviarTexto("1", "Sinto muito.")), iateste.Texto(""),
		iateste.Chamadas(enviarTexto("2", "Vamos ver.")), iateste.Texto(""))
	ag := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	conv := c.receber(t, "5511900000902", "fui demitido ontem")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.agenteDaConversa(t, conv); got != ag {
		t.Fatalf("agente da conversa = %v, queria %v", got, ag)
	}
	p := c.modelo.Pedidos()
	if p[0].Modelo != ia.ModeloRapido || !strings.Contains(p[1].Estavel, instrucoesTrabalhista) || !strings.Contains(p[1].Estavel, instrucoesCriado) ||
		!slices.Contains(nomesDasFerramentas(p[1]), ferramentaTrocarAgente) {
		t.Errorf("o turno não foi do escolhido: %s / %v", p[0].Modelo, nomesDasFerramentas(p[1]))
	}
	c.receber(t, "5511900000902", "e as verbas?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if p := c.modelo.Pedidos(); len(p) != 5 || p[3].Modelo != ia.ModeloConversa || !strings.Contains(p[3].Estavel, instrucoesTrabalhista) {
		t.Errorf("a 2ª mensagem classificou de novo ou saiu do escolhido (%d pedidos)", len(p))
	}
	if e := c.escolhas(t, conv); !slices.Equal(e, []string{"escolheu:" + ag.String()}) {
		t.Errorf("escolhas = %v", e)
	}
}

// Cenário 11 e 14: abaixo de 0,6 ou com o classificador fora, o geral responde e nada gruda.
func TestRoteador_AbaixoOuFalhaFicaNoGeral(t *testing.T) {
	casos := []struct {
		nome       string
		classifica iateste.Passo
		escolha    string
	}{
		{"abaixo", classificou("A1", 0.4), "abaixo:"},
		{"inventado", classificou("A9", 0.9), "nenhum:"},
		{"falhou", iateste.Falha(ia.ErrIndisponivel), "falhou:"},
	}
	for _, cs := range casos {
		t.Run(cs.nome, func(t *testing.T) {
			c := novoCenario(t, cs.classifica, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
			ag := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
			conv := c.receber(t, "5511900000903", "oi")
			if err := c.rodar(t, conv, 1); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(c.modelo.Pedidos()[1].Estavel, instrucoesTrabalhista) || c.agenteDaConversa(t, conv).Valid {
				t.Error("o criado respondeu ou grudou")
			}
			want := cs.escolha
			if cs.nome == "abaixo" {
				want += ag.String() // abaixo guarda o candidato
			}
			if e := c.escolhas(t, conv); !slices.Equal(e, []string{want}) {
				t.Errorf("escolhas = %v, queria %s", e, want)
			}
			if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoRespondeu {
				t.Errorf("turnos = %+v", r)
			}
		})
	}
}

// Cenário 6: o agente da conversa foi arquivado; solta e o geral responde (sem outro ligado, nem classifica).
func TestRoteador_ArquivadoSoltaAConversa(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	ag := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	conv := c.receber(t, "5511900000904", "oi")
	c.exec(t, `UPDATE conversas SET agente_id = $2 WHERE id = $1`, conv, ag)
	c.exec(t, `UPDATE agentes SET arquivado_em = now(), ligado = false WHERE id = $1`, ag)
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if c.agenteDaConversa(t, conv).Valid || strings.Contains(c.modelo.Pedidos()[0].Estavel, instrucoesTrabalhista) {
		t.Error("a conversa ficou com o agente arquivado")
	}
}

// Cenário 7: agente ligado só a outro número não entra na escolha desta conversa.
func TestRoteador_SoOsAgentesDoNumero(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	ag := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	c.exec(t, `UPDATE agentes SET todos_os_numeros = false WHERE id = $1`, ag)
	conv := c.receber(t, "5511900000905", "fui demitido")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if p := c.modelo.Pedidos(); p[0].Modelo != ia.ModeloConversa {
		t.Errorf("classificou com agente de outro número")
	}
}

// Cenário 12: trocar_de_agente solta a conversa; o roteador escolhe de novo na próxima mensagem.
func TestRoteador_TrocarDeAgenteSolta(t *testing.T) {
	trocar := ia.Chamada{ID: "t", Nome: ferramentaTrocarAgente, Entrada: json.RawMessage(`{"motivo":"assunto é de família"}`)}
	c := novoCenario(t, classificou("A1", 0.9), iateste.Chamadas(trocar, enviarTexto("1", "Vou encaminhar.")), iateste.Texto(""))
	c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	conv := c.receber(t, "5511900000906", "quero falar do divórcio")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if c.agenteDaConversa(t, conv).Valid {
		t.Error("trocar_de_agente não soltou a conversa")
	}
	if got := c.meta.enviados(); len(got) != 1 {
		t.Errorf("enviados = %v", got)
	}
}

// Cenário 2: o Testar mostra para qual agente a mensagem iria, sem gravar escolha nem grudar; sem criado, sem escolha.
func TestTestar_MostraAEscolhaDoRoteador(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""),
		classificou("A1", 0.75), iateste.Chamadas(enviarTexto("2", "Olá!")), iateste.Texto(""))
	tela := c.telaDeTeste(t, true)
	if code, r := tela.testar(t, "admin-a", "fui demitido", "publicada"); code != 200 || r.Escolha != nil {
		t.Fatalf("sem criado: %d %+v", code, r.Escolha)
	}
	ag := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	code, r := tela.testar(t, "admin-a", "fui demitido", "publicada")
	if code != 200 || r.Escolha == nil || r.Escolha.AgenteID != ag.String() || r.Escolha.Nome != "Trabalhista" || r.Escolha.Confianca != 0.75 {
		t.Fatalf("escolha = %d %+v", code, r.Escolha)
	}
	var n int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM escolhas_de_agente WHERE tenant_id = $1`, c.tenant).Scan(&n); err != nil || n != 0 {
		t.Errorf("o teste gravou escolha: %d %v", n, err)
	}
}

// Spec 023 com a 029: a escolha que não vira turno (o gatilho já foi respondido) entra no gasto do mês mesmo assim.
func TestRoteador_GatilhoJaRespondidoSomaOGasto(t *testing.T) {
	c := novoCenario(t, comUso(classificou("A1", 0.4), 10, 2, 3))
	c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	conv := c.receber(t, "5511900000907", "oi")
	c.exec(t, `INSERT INTO turnos_agente (tenant_id, conversa_id, mensagem_gatilho_id, resultado, terminado_em)
		SELECT tenant_id, conversa_id, id, 'filtrado', now() FROM mensagens
		WHERE tenant_id = $1 AND conversa_id = $2 ORDER BY enviada_em DESC LIMIT 1`, c.tenant, conv)
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if n, gasto := len(c.modelo.Pedidos()), gastoDoMes(t, c.pool, c.tenant); n != 1 || gasto != 3 {
		t.Errorf("pedidos = %d, gasto do mês = %v; queria 1 e 3", n, gasto)
	}
}

// Cenário 13: a resposta da equipe (spec 021) numa conversa grudada num criado sai com as instruções dele.
func TestRoteador_RespostaDaEquipeNoCriadoGrudado(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Pode remarcar para sexta.")), iateste.Texto(""))
	ag := c.criarAgente(t, "Trabalhista", instrucoesTrabalhista)
	conv := c.receber(t, "5511900000908", "dá para remarcar para sexta?")
	c.exec(t, `UPDATE conversas SET agente_id = $2 WHERE id = $1`, conv, ag)
	_, err := ResponderConsulta(t.Context(), c.pool, c.fila, PedidoResposta{
		Tenant: c.tenant, Consulta: consultaAberta(t, c.pool, c.tenant, conv), Usuario: novoUsuario(t, c.pool, c.tenant, "Dra. Ana"),
		Acao: AcaoResolvi, Texto: "Pode remarcar para sexta às 10h",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.rodarResposta(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	p := c.modelo.Pedidos()[0]
	if !strings.Contains(p.Estavel, instrucoesTrabalhista) || !slices.Contains(nomesDasFerramentas(p), ferramentaTrocarAgente) {
		t.Errorf("a resposta não saiu pelo criado grudado: %v", nomesDasFerramentas(p))
	}
	if len(c.meta.enviados()) != 1 {
		t.Errorf("enviados = %v", c.meta.enviados())
	}
}
