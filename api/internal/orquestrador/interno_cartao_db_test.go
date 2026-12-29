package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// donoDoCartao é um agente com uma ferramenta de nível 3: vira cartão e, no aceite, devolve o que o teste mandar.
type donoDoCartao struct {
	modelo ia.Modelo
	volta  func(context.Context, equipe.Pedido) ia.Resultado
	aviso  string
}

var doCartao = ia.Ferramenta{Nivel: 3, Nome: "criar_pasta", Descricao: "Cria a pasta do cliente", Esquema: json.RawMessage(`{"type":"object"}`)}

func (d donoDoCartao) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	r, err := equipe.Rodar(ctx, d.modelo, ia.Pedido{Mensagens: p.Mensagens, Ferramentas: []ia.Ferramenta{doCartao}},
		func(ctx context.Context, _ ia.Chamada) ia.Resultado { return d.volta(ctx, p) })
	r.Aviso = d.aviso
	return r, err
}

// aceitarPorHTTP clica em Confirmar no cartão e devolve o status e o corpo.
func (a ambienteInterno) aceitarPorHTTP(t *testing.T, e equipeInterna, id string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), quem(e.tenant, e.usuario)), http.MethodPost, "/", strings.NewReader("{}"))
	r.SetPathValue("id", id)
	w := httptest.NewRecorder()
	a.cartoes().aceitarHTTP(w, r)
	return w.Code, w.Body.String()
}

// Spec 092: vale para toda ferramenta que passa pelo cartão. O que não foi feito mostra o motivo e a proposta segue
// aberta; "Feito" só quando a ferramenta fez.
func TestInterno_CartaoSoDizFeitoQuandoAFerramentaFez(t *testing.T) {
	devolver := func(v any) func(context.Context, equipe.Pedido) ia.Resultado {
		return func(ctx context.Context, p equipe.Pedido) ia.Resultado {
			return equipe.Devolver(ctx, doCartao.Nome, p.Quem.TenantID, v, nil, "")
		}
	}
	recusar := func(frase string) func(context.Context, equipe.Pedido) ia.Resultado {
		return func(ctx context.Context, p equipe.Pedido) ia.Resultado {
			return equipe.Recusar(ctx, doCartao.Nome, p.Quem.TenantID, frase)
		}
	}
	casos := []struct {
		nome   string
		volta  func(context.Context, equipe.Pedido) ia.Resultado
		codigo int
		quer   string
	}{
		{"falta dado", devolver(map[string]any{"proposta": true, "faltando": []string{"responsavel", "prazo"}}), 422, "falta o responsável e o prazo"},
		{"recusou", recusar("Processo não encontrado pelo CNJ; pergunte à pessoa."), 422, "Processo não encontrado pelo CNJ."},
		{"recusa que fala com o modelo", recusar("Use o id de uma pasta que buscar_pasta devolveu."), 422, "Peça de novo ao Caco"},
		{"só abriu divergência", devolver(map[string]string{"resultado": "divergencia"}), 200, "Não troquei"},
		{"já estava igual", devolver(map[string]string{"resultado": "igual"}), 200, "Já estava"},
		{"fez", devolver(map[string]string{"pastaId": "1"}), 200, "Feito: Cria a pasta do cliente"},
		{"começou e contou em texto", func(context.Context, equipe.Pedido) ia.Resultado {
			return ia.Resultado{Conteudo: "Comecei a importar a pasta. Diga isso à pessoa; o resultado chega nesta conversa quando terminar."}
		}, 200, "Comecei a importar a pasta. O resultado chega nesta conversa"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoInterno(t, classificou("controladoria", 0.9))
			e := a.equipe(t)
			a.n.agentes.Controladoria = donoDoCartao{volta: c.volta, modelo: iateste.Novo(
				iateste.Chamadas(ia.Chamada{ID: "c1", Nome: doCartao.Nome, Entrada: json.RawMessage(`{}`)}), iateste.Texto("Deixei no cartão."))}
			a.perguntar(t, e)
			id := a.propostaDaConversa(t, e)
			codigo, corpo := a.aceitarPorHTTP(t, e, id.String())
			if codigo != c.codigo || !strings.Contains(corpo, c.quer) || strings.Contains(corpo, "buscar_pasta") {
				t.Errorf("aceite = %d %s; quer %d com %q", codigo, corpo, c.codigo, c.quer)
			}
			quer := internaAceita
			if c.codigo != http.StatusOK {
				quer = internaAberta
			}
			if got := a.status(t, e, id); got != quer {
				t.Errorf("proposta = %q, quer %q", got, quer)
			}
		})
	}
}

// Spec 114, item 11: a pasta foi criada, mas o documento anexado não é deste cartão; o aceite diz os dois.
func TestInterno_CartaoAceitoDizQueODocumentoFicouDeFora(t *testing.T) {
	const aviso = "O documento ainda não está na pasta do cliente."
	a := novoInterno(t, classificou("controladoria", 0.9))
	e := a.equipe(t)
	a.n.agentes.Controladoria = donoDoCartao{aviso: aviso, modelo: iateste.Novo(
		iateste.Chamadas(ia.Chamada{ID: "c1", Nome: doCartao.Nome, Entrada: json.RawMessage(`{}`)}), iateste.Texto("Deixei no cartão.")),
		volta: func(ctx context.Context, p equipe.Pedido) ia.Resultado {
			return equipe.Devolver(ctx, doCartao.Nome, p.Quem.TenantID, map[string]string{"pastaId": "1"}, nil, "")
		}}
	a.perguntar(t, e)
	codigo, corpo := a.aceitarPorHTTP(t, e, a.propostaDaConversa(t, e).String())
	if codigo != http.StatusOK || !strings.Contains(corpo, "Feito: Cria a pasta do cliente") || !strings.Contains(corpo, aviso) {
		t.Errorf("aceite = %d %s", codigo, corpo)
	}
}

// Pela fala, o "confirma" diz o mesmo que o cartão.
func TestInterno_ConfirmaPelaFalaDizOQueFalta(t *testing.T) {
	a := novoInterno(t, classificou("controladoria", 0.9))
	e := a.equipe(t)
	a.n.agentes.Controladoria = donoDoCartao{modelo: iateste.Novo(
		iateste.Chamadas(ia.Chamada{ID: "c1", Nome: doCartao.Nome, Entrada: json.RawMessage(`{}`)}), iateste.Texto("Deixei no cartão.")),
		volta: func(ctx context.Context, p equipe.Pedido) ia.Resultado {
			return equipe.Devolver(ctx, doCartao.Nome, p.Quem.TenantID, map[string]any{"faltando": []string{"prazo"}}, nil, "")
		}}
	a.perguntar(t, e)
	id := a.propostaDaConversa(t, e)
	a.falar(t, &e, "Confirma")
	if got := a.respostas(t, e); !strings.Contains(got[len(got)-1], "falta o prazo") || a.status(t, e, id) != internaAberta {
		t.Fatalf("confirma = %q, proposta %q", got, a.status(t, e, id))
	}
}

// Tarefa pedida sem responsável nem prazo vira o cartão que deixa completar (spec 057), não um de só confirmar.
func TestInterno_TarefaIncompletaViraCartaoParaCompletar(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	u := usuario.New(a.pool)
	a.n.agentes.Tarefas = tarefas.NovaConversa(a.pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, iateste.Novo(
		iateste.Chamadas(ia.Chamada{ID: "c1", Nome: "criar_tarefa_pela_conversa", Entrada: json.RawMessage(`{"descricao":"Ligar para o cliente"}`)}),
		iateste.Texto("Complete no cartão.")))
	a.perguntar(t, e)
	p, err := a.cartoes().VerProposta(t.Context(), quem(e.tenant, e.usuario), a.propostaDaConversa(t, e))
	if err != nil || p.Tipo != tipoTarefa || p.Status != internaAberta || !slices.Equal(p.Faltando, []string{"responsavel", "prazo"}) {
		t.Fatalf("cartão = %+v, %v; quer o de completar com o que falta", p, err)
	}
	if n := a.contarTarefas(t, e); n != 0 {
		t.Fatalf("criou %d tarefa(s) antes do aceite", n)
	}
}
