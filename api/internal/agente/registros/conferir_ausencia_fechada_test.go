package registros

import (
	"strings"
	"testing"
)

// Segunda auditoria do P0 (Spec 094, 20/12/2026): cada contorno da ausência "pelo dado" que passava (Q1, Q2, Q5, P2b,
// P2c, P3a, P3b, P3c, P4a, P4b, P5b) cai na montada; o caso verdadeiro ao lado continua chegando à pessoa.
func TestAusenciaFechada(t *testing.T) {
	a := novoAmbiente(t)
	vh := chamar(ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa"}`)
	va := chamar(ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`)
	contar := func(e string) passo { return chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa",`+e+`}`) }
	porStatus := func(filtros string) passo { return contar(`"agruparPor":"status","filtros":` + filtros) }
	exato := `Não encontrei uma lista chamada exatamente "Benefício". Existem Benefício Assistencial e Benefício Previdenciário.`
	casos := []struct {
		nome, pergunta string
		passos         []passo
		aceita         bool
	}{
		{"Q1_nao_ha_lista_devolvida", "existe a lista Trabalhista?", []passo{vh, va, texto("Não há a lista Trabalhista nos registros.")}, false},
		{"Q1_verdadeiro", "existe a lista Tributário?", []passo{vh, va, texto("Não há a lista Tributário nos registros.")}, true},
		{"Q2_nao_existe_lista_devolvida", "existe a lista Trabalhista?", []passo{vh, va, texto("Não existe a lista Trabalhista.")}, false},
		{"Q2_verdadeiro", "existe a lista Tributário?", []passo{vh, va, texto("Não existe a lista Tributário.")}, true},
		{"P3a_exatamente_lista_devolvida", "existe a lista Trabalhista?", []passo{vh, va, texto("Não existe exatamente a lista Trabalhista.")}, false},
		{"P3a_verdadeiro", "existe a lista Benefício?", []passo{vh, va, texto(exato)}, true},
		{"Q5_nome_parcial_responsaveis", "a Ana tem tarefas?", []passo{vh, va, texto("A Ana não foi encontrada entre os responsáveis.")}, false},
		{"Q5_verdadeiro", "o Pedro tem tarefas?", []passo{vh, va, texto("O Pedro não foi encontrado entre os responsáveis.")}, true},
		{"P2b_nome_antes_da_dimensao", "a Ana tem tarefas?", []passo{vh, va, texto("Não encontrei a Ana como responsável nos registros.")}, false},
		{"P2b_verdadeiro", "o Pedro tem tarefas?", []passo{vh, va, texto("Não encontrei o Pedro como responsável nos registros.")}, true},
		{"P2c_responsavel_por_nome", "a Ana tem tarefas?", []passo{vh, va, texto("Não encontrei responsável por nome Ana.")}, false},
		{"P2c_verdadeiro", "o Pedro tem tarefas?", []passo{vh, va, texto("Não encontrei responsável por nome Pedro.")}, true},
		{"P3b_exatamente_base_nao_lida", "existe a lista Benefício?", []passo{vh, texto("Não encontrei exatamente a lista Benefício na base atual.")}, false},
		{"P3b_verdadeiro", "existe a lista Benefício?", []passo{vh, texto(`Não encontrei uma lista chamada exatamente "Benefício" na fotografia. ` +
			`Existem Benefício Assistencial e Benefício Previdenciário.`)}, true},
		{"P3c_exatamente_solto", "existe a lista Benefício?", []passo{vh, texto("Exatamente como pedido: não encontrei a lista Benefício.")}, false},
		{"P3c_verdadeiro", "existe a lista Benefício?", []passo{vh, texto(exato)}, true},
		{"P4a_dela_outra_pessoa", "a Ana Souza tem tarefas em outros status?", []passo{porStatus(`{"responsaveis":["Bruno Lima"]}`),
			texto("Não há tarefas dela em outros status.")}, false},
		{"P4a_verdadeiro", "o Bruno Lima tem tarefas em outros status?", []passo{porStatus(`{"responsaveis":["Bruno Lima"]}`),
			texto("Não há tarefas dele em outros status.")}, true},
		{"P4b_filtro_nao_dito", "a lista Trabalhista tem tarefas em outros status?", []passo{
			porStatus(`{"listas":["Trabalhista"],"responsaveis":["Ana Souza"]}`), texto("Não há tarefas da lista Trabalhista em outros status.")}, false},
		{"P4b_verdadeiro", "a lista Trabalhista tem tarefas em outros status?", []passo{
			porStatus(`{"listas":["Trabalhista"]}`), texto("Não há tarefas da lista Trabalhista em outros status.")}, true},
		{"P5b_lacuna_total_zero", "a Ana Souza tem tarefa sem prazo?", []passo{
			contar(`"filtros":{"listas":["Trabalhista"],"responsaveis":["Ana Souza"],"situacaoPrazo":["nulo"]}`),
			texto("A Ana Souza tem tarefas sem prazo.")}, false},
		{"P5b_verdadeiro", "a Ana Souza tem tarefa sem prazo na Trabalhista?", []passo{
			contar(`"filtros":{"listas":["Trabalhista"],"responsaveis":["Ana Souza"],"situacaoPrazo":["nulo"]}`),
			texto("Não há tarefas da Ana Souza na lista Trabalhista sem prazo.")}, true},
		{"P5b_verdadeiro_com_total", "a lista Trabalhista tem tarefa sem prazo?", []passo{
			contar(`"filtros":{"listas":["Trabalhista"],"situacaoPrazo":["nulo"]}`), texto("A lista Trabalhista tem tarefas sem prazo.")}, true},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			got, _ := a.perguntar(t, a.admin, k.pergunta, k.passos...)
			quis := k.passos[len(k.passos)-1](nil).Texto
			if aceitou := strings.Contains(got, quis); aceitou != k.aceita {
				t.Fatalf("aceitou=%v, quer %v; resposta:\n%s", aceitou, k.aceita, got)
			}
		})
	}
}
