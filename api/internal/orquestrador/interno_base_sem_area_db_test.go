package orquestrador

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 113, itens 2 e 4, contra o Postgres com os modelos falsos: prova o encanamento, não a escolha do modelo.

const (
	comBusca = `{"dominio": "nenhum", "confianca": 0.9, "buscas": ["quanto recebi?"]}` // igual à pergunta: não reformula, mas é pergunta
	semBusca = `{"dominio": "nenhum", "confianca": 0.9, "buscas": []}`
	situacao = "não validada, ninguém do escritório conferiu"
)

// comAcervo liga o agente do acervo de verdade; só a direção vê o trecho restrito.
func (a ambienteInterno) comAcervo(m *iateste.Falso, geral ...acervo.Trecho) {
	a.n.agentes.Acervo = acervo.New(func(ctx context.Context, _, _ pgtype.UUID, _, _ string) ([]acervo.Trecho, error) {
		if conhecimento.DaDirecao(ctx) {
			return append(slices.Clone(geral), acervo.Trecho{Fonte: "Sócios.md", Conteudo: "SECRETO"}), nil
		}
		return slices.Clone(geral), nil
	}, m)
}

func TestSemArea_RespondePeloAcervo(t *testing.T) {
	trecho := acervo.Trecho{Fonte: "Rotina.md", Situacao: situacao, Conteudo: "A diligência custa R$ 80."}
	oficial := acervo.Trecho{Fonte: "Tabela.md", Conteudo: respostaDaBase}
	historico := acervo.Trecho{Fonte: "Tabela antiga.md", Situacao: conhecimento.FraseHistorica + ", valeu até 31/12/2025", Conteudo: "Serviço Alfa: R$ 99,00"}
	const daRotina = "Custa R$ 80, segundo material não validado."
	for nome, c := range map[string]struct {
		classificou string
		base        []acervo.Trecho
		acervo      []acervo.Trecho
		diz         string // o que o modelo do acervo escreve
		quer        string // o começo da resposta
		dominio     string
		noAcervo    int // chamadas ao modelo do acervo
	}{
		"só em fonte não validada":    {comBusca, nil, []acervo.Trecho{trecho}, daRotina, daRotina, dominioAcervo, 1},
		"só o histórico na base":      {comBusca, []acervo.Trecho{historico}, []acervo.Trecho{trecho}, daRotina, daRotina, dominioAcervo, 1},
		"histórico e oficial":         {comBusca, []acervo.Trecho{oficial, historico}, []acervo.Trecho{trecho}, daRotina, "livre", dominioNenhum, 0},
		"classificador sem formato":   {"Custa caro.", nil, []acervo.Trecho{trecho}, daRotina, daRotina, dominioAcervo, 1},
		"classificador cortado":       {`{"dominio": "nen`, nil, nil, daRotina, "livre", dominioNenhum, 0},
		"a base oficial respondeu":    {comBusca, []acervo.Trecho{oficial}, []acervo.Trecho{trecho}, daRotina, "livre", dominioNenhum, 0},
		"só conversa":                 {semBusca, nil, []acervo.Trecho{trecho}, daRotina, "livre", dominioNenhum, 0},
		"sem acervo e sem tribunal":   {comBusca, nil, []acervo.Trecho{{Conteudo: "Não consultei.", Aviso: true}}, daRotina, "Não consultei.\n\nlivre", dominioNenhum, 0},
		"o acervo não achou":          {comBusca, nil, nil, daRotina, "livre", dominioNenhum, 0},
		"os trechos não respondem":    {comBusca, nil, []acervo.Trecho{trecho}, "Não encontrei isso no acervo. Veja com a Ana.", "livre", dominioNenhum, 1},
		"citação que o trecho não dá": {comBusca, nil, []acervo.Trecho{trecho}, "Pelo art. 999 do CPC.", "Pelo art. 999 do CPC.\n\n" + avisoNaoConfirmado + "art. 999 do CPC.", dominioAcervo, 1},
	} {
		a := novoInterno(t, iateste.Texto(c.classificou), iateste.Texto("livre"))
		m := iateste.Novo(iateste.Texto(c.diz))
		a.comAcervo(m, c.acervo...)
		a.n.ComBase(baseCom(c.base...))
		e := a.equipe(t)
		a.perguntar(t, e)
		if got := a.respostas(t, e); len(got) != 1 || !strings.HasPrefix(got[0], c.quer) {
			t.Errorf("%s: respostas = %q", nome, got)
		}
		if d, r := a.pedido(t, e); d.String != c.dominio || r.String != resultadoRespondeu {
			t.Errorf("%s: pedido = %s, %s", nome, d.String, r.String)
		}
		ps := m.Pedidos()
		if len(ps) != c.noAcervo {
			t.Fatalf("%s: %d chamadas ao acervo, quer %d", nome, len(ps), c.noAcervo)
		}
		if len(ps) > 0 && (!strings.Contains(ps[0].Volatil, situacao) || strings.Contains(ps[0].Volatil, "SECRETO") || strings.Contains(ps[0].Volatil, tituloDaBase)) {
			t.Errorf("%s: o acervo recebeu %s", nome, ps[0].Volatil)
		}
	}
}

// Item 4: a fonte da direção chega por esse caminho só a quem a vê.
func TestSemArea_AcervoRespeitaAPermissao(t *testing.T) {
	for papel, quer := range map[string]string{"admin": "achei", "atendente": "livre"} {
		a := novoInterno(t, iateste.Texto(comBusca), iateste.Texto("livre"))
		m := iateste.Novo(iateste.Texto("achei"))
		a.comAcervo(m)
		e := a.equipe(t)
		if _, err := a.pool.Exec(t.Context(), `UPDATE usuarios SET papel = $3 WHERE tenant_id = $1 AND id = $2`, e.tenant, e.usuario, papel); err != nil {
			t.Fatal(err)
		}
		a.perguntar(t, e)
		if got := a.respostas(t, e); len(got) != 1 || !strings.HasPrefix(got[0], quer) || len(m.Pedidos()) != map[string]int{"admin": 1}[papel] {
			t.Errorf("%s: respostas = %q, %d chamadas ao acervo", papel, got, len(m.Pedidos()))
		}
	}
}

// Item 2: a citação inventada ganha o aviso em qualquer área; a que a busca antecipada do acervo trouxe, não.
func TestConferencia_EmTodaArea(t *testing.T) {
	const inventada = "Cabe pelo art. 999 do CPC."
	aviso := avisoNaoConfirmado + "art. 999 do CPC."
	a := novoInterno(t, classificou(dominioAcervo, 0.9))
	a.comAcervo(iateste.Novo(iateste.Texto("Pelo art. 335 do CPC, em 15 dias. "+inventada)), acervo.Trecho{Fonte: "Manual.md", Conteudo: "Art. 335 do CPC: contestação em 15 dias."})
	e := a.equipe(t)
	a.perguntar(t, e)
	if got := a.respostas(t, e); len(got) != 1 || !strings.Contains(got[0], aviso) || strings.Contains(got[0], avisoNaoConfirmado+"art. 335") {
		t.Errorf("acervo = %q", got)
	}
	b := novoInterno(t, classificou(dominioProcessos, 0.9))
	b.n.agentes.Processos = processos.NovaEquipe(b.pool, iateste.Novo(iateste.Texto(inventada)))
	eb := b.equipe(t)
	b.perguntar(t, eb)
	if got := b.respostas(t, eb); len(got) != 1 || !strings.Contains(got[0], aviso) {
		t.Errorf("processos = %q", got)
	}
	for dominio, quer := range map[string]bool{dominioTarefas: true, dominioEnsino: false, dominioRegistros: false} {
		c := novoInterno(t, classificou(dominio, 0.9))
		area := &agenteFalso{resposta: equipe.Resposta{Texto: inventada + " A tarefa tem prazo de 5 dias."}}
		c.n.agentes = Agentes{Tarefas: area, Ensino: area, Registros: area}
		c.n.ComConsultaEstruturada(func(context.Context, pgtype.UUID) (bool, error) { return true, nil })
		ec := c.equipe(t)
		c.perguntar(t, ec)
		if got := c.respostas(t, ec); len(got) != 1 || strings.Contains(got[0], aviso) != quer || strings.Contains(got[0], "prazo de 5 dias. Confira") {
			t.Errorf("%s = %q", dominio, got)
		}
	}
}
