package registros

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// historicoDuasBases conta 8 na histórica (com aviso) e 5 na atual, ou recusa a atual.
type historicoDuasBases struct {
	historicoFalso
	recusarAtual bool
}

func (f *historicoDuasBases) Contar(_ context.Context, _ sessao.Identidade, c historico.Consulta) (historico.Contagem, error) {
	f.contar++
	if c.Base == "atual" {
		if f.recusarAtual {
			return historico.Contagem{}, historico.ErrBaseAtualRestrita
		}
		return historico.Contagem{Total: 5, Base: "atual", Assinatura: "77aa00bb11cc22dd", Avisos: []string{}}, nil
	}
	return historico.Contagem{Total: 8, Base: "historico", Assinatura: assinaturaReal, Avisos: []string{"aviso da histórica"}}, nil
}

// chamadas monta um passo com várias chamadas de ferramenta, cada uma {nome, entrada}.
func chamadas(pares ...[2]string) iateste.Passo {
	var cs []ia.Chamada
	for i, p := range pares {
		cs = append(cs, ia.Chamada{ID: p[0] + string(rune('a'+i)), Nome: p[0], Entrada: json.RawMessage(p[1])})
	}
	return iateste.Passo{Resposta: ia.Resposta{Chamadas: cs, Uso: usoPasso}}
}

const (
	contarHist  = `{"entidade":"clickup_tarefa","base":"historico"}`
	contarAtual = `{"entidade":"clickup_tarefa","base":"atual"}`
	valoresHist = `{"entidade":"clickup_tarefa","base":"historico"}`
)

// Médio 1 da reauditoria: valores_dos_filtros e depois duas contagens; a ferramenta diz "fonte":1 e "fonte":2
// (não 2 e 3, a ordem das chamadas), a repetida ganha o mesmo n, e o texto com esses [n] passa.
func TestMarcaFonte_NumeroVemDaFerramenta(t *testing.T) {
	f := &historicoDuasBases{historicoFalso: historicoFalso{ligada: true}}
	m := iateste.Novo(chamadas([2]string{ValoresDosFiltros.Nome, valoresHist}, [2]string{ContarRegistros.Nome, contarHist}, [2]string{ContarRegistros.Nome, contarAtual}),
		falar("Na base histórica são 8 [1]. Hoje, na base atual, são 5 [2]."))
	r := perguntarA(t, f, m, "quantas na histórica e hoje?")
	res := m.Pedidos()[1].Mensagens[len(m.Pedidos()[1].Mensagens)-1].Resultados
	if len(res) != 3 || strings.Contains(res[0].Conteudo, `"fonte"`) || !strings.Contains(res[1].Conteudo, abreDado+`{"fonte":1,`) ||
		!strings.Contains(res[2].Conteudo, abreDado+`{"fonte":2,`) {
		t.Fatalf("marcas: %+v", res)
	}
	if !strings.HasPrefix(r.Texto, "Na base histórica são 8 [1]. Hoje, na base atual, são 5 [2].") || !strings.Contains(r.Texto, "\n[2] contar_registros · base atual") {
		t.Fatalf("resposta: %q", r.Texto)
	}
	c := novoColhido()
	c.guardar(ContarRegistros.Nome, json.RawMessage(contarHist), ia.Resultado{Conteudo: contagemJSON(8, "")})
	c.guardar(ContarRegistros.Nome, json.RawMessage(contarHist), ia.Resultado{Conteudo: contagemJSON(8, "")})
	if c.ultimaFonte != 1 || len(c.fontes) != 1 {
		t.Fatalf("repetida: n=%d fontes=%d", c.ultimaFonte, len(c.fontes))
	}
}

// Médio 1: [n] fora do intervalo é falha e não é lido como número.
func TestMarcaFonte_ForaDoIntervalo(t *testing.T) {
	c := colhidoCom(t, contou(8, ""))
	if f := conferir("São 8 [3].", "quantas?", c); !contem(f, FalhaNumeroSemFonte) || contem(f, FalhaNumero) {
		t.Fatalf("falhas %v", f)
	}
}

// Médio 2: lista numerada em Markdown; o "1." e o "2." não são número nem prova.
func TestMarcaFonte_ListaNumerada(t *testing.T) {
	duas := func(c *colhido) {
		c.guardar(ContarRegistros.Nome, json.RawMessage(contarAtual),
			ia.Resultado{Conteudo: `{"total":5,"base":"atual","assinatura":"77aa00bb11cc22","avisos":[]}`})
	}
	c := colhidoCom(t, contou(8, ""), duas)
	if f := conferir("1. Histórica: 8 [1]\n2. Atual: 5 [2]", "quantas?", c); len(f) > 0 {
		t.Fatalf("lista certa recusada: %v", f)
	}
	if f := conferir("1. Histórica: 8 [1]\n2. Atual: 2 [2]", "quantas?", c); !contem(f, FalhaNumeroSemFonte) {
		t.Fatalf("marcador de lista virou prova: %v", f)
	}
	um := colhidoCom(t, func(c *colhido) {
		c.guardar(ContarRegistros.Nome, json.RawMessage(contarHist),
			ia.Resultado{Conteudo: `{"total":4,"base":"historico","assinatura":"77aa00bb11cc22","avisos":[]}`})
	})
	if f := conferir("1. São 4 tarefas.\n2. Total: 2 tarefas.", "quantas?", um); !contem(f, FalhaNumero) {
		t.Fatalf("o 2 do marcador provou a contagem 2: %v", f)
	}
}

// Baixo 1: o aviso da consulta feita antes da recusa não sai junto com a recusa.
func TestMarcaFonte_AvisoAnteriorNaoSaiComARecusa(t *testing.T) {
	r := perguntarA(t, &historicoDuasBases{historicoFalso: historicoFalso{ligada: true}, recusarAtual: true},
		iateste.Novo(chamadas([2]string{ContarRegistros.Nome, contarHist}), chamadas([2]string{ContarRegistros.Nome, contarAtual}), falar("Sem número.")), "e hoje?")
	if r.Texto != FraseSemPermissaoBaseAtual {
		t.Fatalf("recusa com aviso ou rodapé: %q", r.Texto)
	}
}

func perguntarA(t *testing.T, h Historico, m *iateste.Falso, pergunta string) equipe.Resposta {
	t.Helper()
	r, err := New(h, m).ResponderEquipe(t.Context(), equipe.Pedido{Quem: atendente,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pergunta}}})
	if err != nil {
		t.Fatalf("responder: %v", err)
	}
	return r
}
