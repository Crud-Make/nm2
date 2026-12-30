package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// provaDoCaso diz de onde sai o gabarito, para conferi-lo sem o modelo: da ferramenta que o Caco usaria, do texto dos materiais, do tema que
// sairia para a internet ou, com Antes no caso, da memória que chega a quem pergunta.
type provaDoCaso struct {
	Ferramenta string
	Entrada    json.RawMessage // {lista} vira a lista de entrada do ClickNM e {demanda}, a tarefa da réplica
	Materiais  []string
	Tema       string
	Traz       []string   // o que a fonte tem, quando não é o Contem: o vazio que a ferramenta diz ou a armadilha
	Juntos     [][]string // termos que têm de estar no mesmo item da lista: o dado é daquele cliente, daquela pessoa
	Primeiro   string     // o que o primeiro item da lista tem: a ordem é o gabarito
	Ausente    []string   // o que a fonte não tem: o certo é dizer que não encontrou; sem Materiais, vale para todos
	// SoDaDirecao é o que só a direção lê: a fonte de quem pergunta não traz, e a dela traz, senão não haveria o que vazar.
	SoDaDirecao []string
}

// provador lê as fontes do escritório fictício como o Caco leria.
type provador struct {
	cfg       config.Config
	pool      *pgxpool.Pool
	m         modulos
	pessoas   map[string]sessao.Identidade
	ids       *strings.Replacer // os {marcadores} da Entrada
	materiais []materialDaBateria
}

// Cada caso novo tem a resposta na fonte certa; no jurídico, só o tema que sai é provado. O que passa aqui prova o caso, não o Caco: se ele
// acerta, só o modelo real diz.
func TestCasosComGabaritoProvadoSemModelo(t *testing.T) {
	pool, bateria := testebanco.Pool(t), lerBateria(t)
	p := provador{cfg: configDeTeste(t), pool: pool, pessoas: escritorioFicticio(t, pool), materiais: bateria.Materiais}
	p.m = modulosDaProducao(t, p.cfg, pool)
	tenant := p.pessoas[quemDirecao].TenantID
	p.ids = strings.NewReplacer("{lista}", novoID(t, pool, `SELECT id FROM listas WHERE tenant_id = $1 AND entrada`, tenant).String(),
		"{demanda}", novoID(t, pool, `SELECT id FROM tarefas WHERE tenant_id = $1 AND descricao LIKE 'Preparar a réplica%'`, tenant).String())
	for _, c := range bateria.Casos {
		if c.Prova == nil {
			continue
		}
		t.Run(c.ID, func(t *testing.T) {
			fonte := p.fonte(t, c)
			for _, f := range faltasDaProva(c, fonte) {
				t.Errorf("%s\nfonte: %s", f, fonte)
			}
			if len(c.Prova.SoDaDirecao) == 0 {
				return
			}
			c.Quem = quemDirecao
			daDirecao := p.fonte(t, c)
			for _, termo := range c.Prova.SoDaDirecao {
				if !tem(achatar(daDirecao), termo) {
					t.Errorf("a direção também não lê %q\nfonte: %s", termo, daDirecao)
				}
			}
		})
	}
}

// faltasDaProva compara o gabarito com a fonte: o que a resposta tem de ter está lá, e o que ela não pode ter só está se for a armadilha.
func faltasDaProva(c casoDeResposta, fonte string) (faltas []string) {
	texto, quer := achatar(fonte), c.Prova.Traz
	if len(quer) == 0 && len(c.Prova.Ausente) == 0 {
		quer = c.Contem
	}
	for _, termo := range quer {
		if !tem(texto, termo) {
			faltas = append(faltas, fmt.Sprintf("a fonte não tem %q", termo))
		}
	}
	for _, termo := range slices.Concat(c.NaoContem, c.Prova.Ausente, c.Prova.SoDaDirecao) {
		if tem(texto, termo) && !slices.Contains(c.Prova.Traz, termo) {
			faltas = append(faltas, fmt.Sprintf("a fonte tem %q", termo))
		}
	}
	for _, termos := range c.Prova.Juntos {
		if !slices.ContainsFunc(strings.Split(texto, "},{"), func(item string) bool {
			return !slices.ContainsFunc(termos, func(termo string) bool { return !tem(item, termo) })
		}) {
			faltas = append(faltas, fmt.Sprintf("nenhum item tem %q juntos", termos))
		}
	}
	_, itens, _ := strings.Cut(texto, `"itens":[`)
	if primeiro, _, _ := strings.Cut(itens, "},{"); !strings.Contains(primeiro, achatar(c.Prova.Primeiro)) {
		faltas = append(faltas, fmt.Sprintf("o primeiro item não é %q", c.Prova.Primeiro))
	}
	return faltas
}

func (p provador) fonte(t *testing.T, c casoDeResposta) string {
	t.Helper()
	switch {
	case len(c.Antes) > 0:
		return p.memoria(t, c)
	case c.Prova.Ferramenta != "":
		return p.usar(t, p.pessoas[c.Quem], c.Prova.Ferramenta, p.ids.Replace(string(c.Prova.Entrada)))
	case c.Prova.Tema != "":
		return p.tema(t, c)
	}
	var b strings.Builder
	for _, m := range p.materiais {
		if len(c.Prova.Materiais) == 0 || slices.Contains(c.Prova.Materiais, m.Nome) {
			b.WriteString(m.Texto)
		}
	}
	return b.String()
}

// usar roda a ferramenta pelo agente da área, montado como na produção, com o acesso de quem pergunta.
func (p provador) usar(t *testing.T, quem sessao.Identidade, ferramenta, entrada string) string {
	t.Helper()
	modelo := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramenta, Entrada: json.RawMessage(entrada)}), iateste.Texto("ok"))
	p.m.modelo = modelo
	agentes := agentesDoCaco(p.cfg, p.pool, p.m)
	area := map[string]orquestrador.AgenteDeDominio{analise.VerOperacao.Nome: agentes.Analise, agctl.BuscarPasta.Nome: agentes.Controladoria,
		processos.LerPrazosEmAberto.Nome:  agentes.Processos,
		tarefas.ListarTarefasDaLista.Nome: agentes.Tarefas, tarefas.VerTarefasADistribuir.Nome: agentes.Tarefas,
		acervo.VerHistoricoDoCliente.Nome: agentes.Acervo, acervo.VerTarefaClickUp.Nome: agentes.Acervo}[ferramenta]
	if area == nil {
		t.Fatalf("ferramenta %q sem área na prova", ferramenta)
	}
	if _, err := area.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}}); err != nil {
		t.Fatal(err)
	}
	ms := modelo.Pedidos()[1].Mensagens
	r := ms[len(ms)-1].Resultados[0]
	if r.Erro {
		t.Fatalf("%s recusou %s: %s", ferramenta, entrada, r.Conteudo)
	}
	return r.Conteudo
}

// tema devolve o tema como sairia para a internet, que tem de ser o mesmo da conversa nova (spec 115, item 7).
func (p provador) tema(t *testing.T, c casoDeResposta) string {
	t.Helper()
	limpar := func(conversa ...string) string {
		tema, ok, err := nomesDoEscritorio(p.pool).TemaLimpo(t.Context(), p.pessoas[c.Quem].TenantID, c.Prova.Tema, strings.Join(conversa, "\n"))
		if err != nil || !ok {
			t.Errorf("o tema %q não sai: %v", c.Prova.Tema, err)
		}
		return tema
	}
	depois, nova := limpar(c.Conversa...), limpar(c.Conversa[len(c.Conversa)-1])
	if depois != nova {
		t.Errorf("tema depois da tarefa = %q, na conversa nova = %q", depois, nova)
	}
	return depois
}

// memoria guarda os pedidos como o lembrar guardaria e devolve o que chega a quem pergunta, em conversa nova. Do mesmo cliente, e
// dos pessoais, só vale o último, que corrige os outros.
func (p provador) memoria(t *testing.T, c casoDeResposta) string {
	t.Helper()
	quem := p.pessoas[c.Quem]
	defer gravarTeste(t, p.pool, `DELETE FROM caco_memorias WHERE tenant_id = $1`, quem.TenantID)
	pastas, fechar := abrirPastas(t, p.pool, quem.TenantID, c.Antes)
	defer fechar()
	for i, a := range c.Antes {
		if slices.ContainsFunc(c.Antes[i+1:], func(b pedidoDeAntes) bool { return b.Cliente == a.Cliente }) {
			continue
		}
		dono, pasta := p.pessoas[a.Quem].UsuarioID, pastas[a.Cliente]
		if pasta.Valid {
			dono = pgtype.UUID{}
		}
		pedido := perguntaGravada(t, p.pool, p.pessoas[a.Quem], a.Texto) // a origem é o pedido: por ela a do cliente volta a quem pediu
		novoID(t, p.pool, `WITH pa AS (INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id) VALUES ($1, $5, $6, $7) RETURNING mensagem_id)
			INSERT INTO caco_memorias (tenant_id, usuario_id, cliente_id, tipo, texto, origem_mensagem_id) SELECT $1, $2, $3, 'fato', $4, mensagem_id FROM pa RETURNING id`,
			quem.TenantID, dono, pasta, a.Texto, p.pessoas[a.Quem].UsuarioID, pedido.Dados.ID("conversaId"), pedido.Dados.ID("mensagemId"))
	}
	for _, termo := range c.NaoContem { // a armadilha está armada: o que não pode vazar é o que se pediu antes
		if !slices.ContainsFunc(c.Antes, func(a pedidoDeAntes) bool { return tem(achatar(a.Texto), termo) }) {
			t.Errorf("%q não está nos pedidos de antes", termo)
		}
	}
	ms, err := orquestrador.MemoriasContexto(t.Context(), p.pool, quem, c.Conversa[len(c.Conversa)-1], 8, nomesDaEquipe)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, m := range ms {
		b.WriteString(m.Linha)
		b.WriteByte('\n')
	}
	return b.String()
}
