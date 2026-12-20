package registros

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	errBaseAtual = historico.ErrBaseAtualRestrita
	errSemLista  = historico.ErrFiltroAmbiguo{Campo: "listas", Candidatos: []string{}}
)

// #14, #15: os grupos especiais vão ao modelo com o rótulo de exibição, e a conferência aceita esse rótulo.
func TestRotulos_ExibicaoNoResultadoENaConferencia(t *testing.T) {
	casos := []struct{ agrupar, tecnico, exibido string }{
		{"responsavel", "(nulo)", "sem responsável (campo nulo)"},
		{"responsavel", "(lista vazia)", "sem responsável (lista vazia)"},
		{"mes_prazo", "(nulo)", "sem prazo"},
		{"mes_prazo", "(sem data válida)", "prazo sem data válida"},
		{"status", "(nulo)", "sem valor"},
		{"status", "em andamento", "em andamento"},
	}
	for _, c := range casos {
		if got := RotuloExibicao(c.agrupar, c.tecnico); got != c.exibido {
			t.Errorf("%s %s: %q", c.agrupar, c.tecnico, got)
		}
	}
	ctx, _ := gravados(t)
	params := json.RawMessage(`{"entidade":"clickup_tarefa","agruparPor":"responsavel"}`)
	v := historico.Contagem{Total: 3, Base: "historico", Assinatura: assinaturaReal, Grupos: []historico.Grupo{
		{Rotulo: "Ana Souza", Total: 2}, {Rotulo: "(nulo)", Total: 1}}}
	r, _ := devolver(ctx, sessao.Identidade{}, ContarRegistros.Nome, params, v, nil)
	if !strings.Contains(r.Conteudo, `"sem responsável (campo nulo)"`) || strings.Contains(r.Conteudo, `"(nulo)"`) || v.Grupos[1].Rotulo != "(nulo)" {
		t.Fatalf("rótulo: %s", r.Conteudo)
	}
	c := novoColhido()
	c.guardar(ContarRegistros.Nome, params, r)
	texto := "São 3 tarefas.\n- Ana Souza: 2\n- sem responsável (campo nulo): 1"
	if f := conferir(texto, "quantas por responsável?", c); len(f) > 0 {
		t.Fatalf("rótulo de exibição recusado: %v", f)
	}
	if !strings.Contains(montar("", c), "- sem responsável (campo nulo): 1") {
		t.Fatalf("montada: %s", montar("", c))
	}
}

// Cada erro do módulo cai na classe certa; ambíguo com candidatos pede escolha; desconhecido é falha técnica.
func TestRecusa_Classes(t *testing.T) {
	casos := []struct {
		err   error
		frase string
	}{
		{historico.ErrBaseAtualRestrita, FraseSemPermissaoBaseAtual},
		{errSemLista, PrefixoSemInformacao},
		{historico.ErrNaoEncontrado, FraseSemFotografia},
		{errors.New("timeout do banco"), FraseFalhaConsulta},
		{historico.ErrFiltroAmbiguo{Campo: "listas", Candidatos: []string{"A", "B"}}, "Pergunte à pessoa qual"},
		{historico.ErrPermissoesMudaram, "do início"},
		{historico.ErrCursorInvalido, "sem cursor"},
	}
	for _, c := range casos {
		ctx, _ := gravados(t)
		r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, nil, c.err)
		if !r.Erro || !strings.HasPrefix(r.Conteudo, c.frase) && !strings.Contains(r.Conteudo, c.frase) {
			t.Errorf("%v: %q", c.err, r.Conteudo)
		}
		semTente := strings.HasPrefix(r.Conteudo, PrefixoSemPermissao) || strings.HasPrefix(r.Conteudo, PrefixoSemInformacao)
		if primeira, _, _ := strings.Cut(r.Conteudo, "\n"); semTente && strings.Contains(primeira, "tente de novo") {
			t.Errorf("recusa pede tentar de novo: %q", primeira)
		}
	}
	if got := FraseSemInformacao("listas", []string{"Tributário"}); got != `Sem informação: não há a lista "Tributário" nos registros que você pode ver.` {
		t.Fatalf("frase: %q", got)
	}
	c := novoColhido()
	c.guardar(ContarRegistros.Nome, nil, ia.Resultado{Erro: true, Conteudo: "O valor do filtro listas é ambíguo."})
	if len(c.recusas) != 0 {
		t.Fatal("ambíguo virou recusa")
	}
}
