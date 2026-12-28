package registros

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// contouAgrupado é uma contagem como o módulo devolve, com grupos opcionais (chave nula é a lacuna).
func contouAgrupado(total int, agrupado, grupos string) func(*colhido) {
	return func(c *colhido) {
		c.guardar(ContarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa","agruparPor":"`+agrupado+`"}`),
			ia.Resultado{Conteudo: `{"total":` + itoa(total) + `,"base":"historico","assinatura":"` + assinaturaReal +
				`","grupos":[` + grupos + `]}`})
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// listou devolve c01 com status e prazo e sem responsável; c99 pedida e não devolvida.
func TestAusenciaSemBase(t *testing.T) {
	casos := []struct {
		nome, texto string
		consulta    func(*colhido)
		falha       bool
	}{
		{"IDDevolvidoDitoNaoLocalizado", "Não localizei a c01.", listou("c01", "c01"), true},
		{"IDPedidoNaoDevolvido", "Não localizei a c99.", listou("c99"), false},
		{"IDNuncaPedido", "Não encontrei a tarefa t003.", listou("c01", "c01"), true},
		{"PrazoDitoVazioMasVeio", "A c01 não tem prazo definido.", listou("c01", "c01"), true},
		{"PrazoDepoisDoID", "Não há prazo cadastrado para a tarefa c01.", listou("c01", "c01"), true},
		{"ResponsavelVazioDeFato", "Não há responsável na c01.", listou("c01", "c01"), false},
		{"ItemDeLista", "- c01: sem responsável", listou("c01", "c01"), false},
		{"StatusEmBranco", "O status da c01 está em branco.", listou("c01", "c01"), true},
		{"CampoQueNenhumaFerramentaDevolve", "A c01 está sem data de conclusão.", listou("c01", "c01"), true},
		{"CampoSemNome", "Esse campo está em branco na c01.", listou("c01", "c01"), true},
		{"SemIDTodosVazios", "As tarefas estão sem responsável.", listou("c01", "c01"), false},
		{"SemIDNenhumItem", "Não há prazo definido.", contouAgrupado(3, "", ""), true},
		{"LacunaAgrupada", "São 3 tarefas sem responsável.", contouAgrupado(3, "responsavel", `{"chave":null,"rotulo":"(nulo)","total":3}`), false},
		{"NenhumaComTotal", "Nenhuma tarefa no espaço Jurídico.", contouAgrupado(4, "", ""), true},
		{"NenhumaComTotalZero", "Nenhuma tarefa no espaço Jurídico.", contouAgrupado(0, "", ""), false},
		{"NenhumaNoGrupoComTotal", "Nenhuma tarefa em andamento.", func(c *colhido) {
			contouAgrupado(0, "", "")(c)
			contouAgrupado(5, "status", `{"chave":"em andamento","rotulo":"em andamento","total":5}`)(c)
		}, true},
		{"NaoConcluidaNaoEAusencia", "A c01 ainda não foi concluída; está em andamento.", listou("c01", "c01"), false},
		{"NaoAtrasadaNaoEAusencia", "A c01 não está atrasada.", listou("c01", "c01"), false},
		{"NaoTenhoPermissao", "Não tenho permissão para ver esse espaço.", listou("c01", "c01"), false},
		{"FraseFixaCorreta", FraseCampoVazio("c01", "responsável"), listou("c01", "c01"), false},
		{"FraseFixaNaoLocalizadoCorreta", FraseNaoLocalizado("c99"), listou("c99"), false},
		{"FraseFixaCampoInexistente", FraseCampoInexistente("processo") + " " + FraseAcervo, listou("c01", "c01"), false},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			c := novoColhido()
			k.consulta(c)
			if got := len(ausenciaSemBase(k.texto, c)) > 0; got != k.falha {
				t.Fatalf("%q: falha=%v, queria %v", k.texto, got, k.falha)
			}
		})
	}
}

// Na conferência inteira, a ausência falsa troca a resposta pela montada.
func TestConferir_AusenciaLivreFalsaFalha(t *testing.T) {
	c := novoColhido()
	listou("c01", "c01")(c)
	if fs := conferir("A c01 não tem prazo definido.", "qual o prazo da c01?", c); !contem(fs, FalhaAusenciaSemBase) {
		t.Fatalf("falhas %v sem %s", fs, FalhaAusenciaSemBase)
	}
}
