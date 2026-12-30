package tarefa

import (
	"fmt"
	"slices"
)

// Tetos das listas do relatório (RelatorioImportacao do contrato): o que passa só conta.
const (
	maxFalhasRelatorio = 1000
	maxListaRelatorio  = 500
	maxNomeNoRelatorio = 120
)

// O motivo do item que entrou sem uma parte começa com "entrou": é por ele que a CoberturaImportacao não o conta como fora.
const motivoCortado = "entrou cortado em %d caracteres: o texto inteiro está no ClickUp"

// contagemRelatorio é quantos de um tipo a importação criou e quantos atualizou pelo mapa.
type contagemRelatorio struct {
	Importados  int `json:"importados"`
	Atualizados int `json:"atualizados"`
}

// falhaImportacao é o FalhaImportacao do contrato.
type falhaImportacao struct {
	Tipo      string `json:"tipo"`
	IDExterno string `json:"idExterno"`
	Nome      string `json:"nome,omitempty"`
	Motivo    string `json:"motivo"`
	// TarefaIDExterno e Tamanho vão nas falhas de anexo (spec 100, item 14).
	TarefaIDExterno string `json:"tarefaIdExterno,omitempty"`
	Tamanho         int64  `json:"tamanho,omitempty"`
	// semPerda diz que a falha não deixou dado para a próxima rodada buscar (a lista foi apagada no ClickUp).
	semPerda bool
}

// seguraMarco são os tipos de falha que não deixam o marco do incremental avançar (spec 102, cenário 5).
var seguraMarco = map[string]bool{tipoMapaEspaco: true, tipoMapaPasta: true, tipoMapaLista: true, "tarefa": true, "ligacao": true}

// pessoaSemPar é a pessoa do ClickUp sem e-mail igual na equipe.
type pessoaSemPar struct {
	Nome  string `json:"nome"`
	Email string `json:"email,omitempty"`
}

// campoSemPar é o campo do ClickUp de tipo que o NM não tem.
type campoSemPar struct {
	Nome string `json:"nome"`
	Tipo string `json:"tipo"`
}

// relatorioImportacao é o RelatorioImportacao do contrato, gravado a cada passo junto do cursor.
type relatorioImportacao struct {
	Contagens     map[string]*contagemRelatorio `json:"contagens"`
	Falhas        []falhaImportacao             `json:"falhas"`
	FalhasTotal   int                           `json:"falhasTotal"`
	PessoasSemPar []pessoaSemPar                `json:"pessoasSemPar"`
	CamposSemPar  []campoSemPar                 `json:"camposSemPar"`
	Automacoes    []string                      `json:"automacoes"`
	// Credenciais são os itens que traziam senha ou chave (spec 102, cenário 13); o valor nunca vem.
	Credenciais      []credencialRetirada `json:"credenciais"`
	CredenciaisTotal int                  `json:"credenciaisTotal"`
	Vinculos         *vinculosImportacao  `json:"vinculos,omitempty"`
	// impede e credenciaisAlem ficam no cursor, não no relatório: as listas são cortadas e o contrato não tem estes campos.
	impede          bool
	credenciaisAlem []string
}

func novoRelatorio() *relatorioImportacao {
	return &relatorioImportacao{
		Contagens: map[string]*contagemRelatorio{}, Falhas: []falhaImportacao{},
		PessoasSemPar: []pessoaSemPar{}, CamposSemPar: []campoSemPar{}, Automacoes: []string{}, Credenciais: []credencialRetirada{},
	}
}

func (r *relatorioImportacao) contar(tipo string, novo bool) {
	c := r.Contagens[tipo]
	if c == nil {
		c = &contagemRelatorio{}
		r.Contagens[tipo] = c
	}
	if novo {
		c.Importados++
		return
	}
	c.Atualizados++
}

// falhou registra um item que não entrou; passa de 1000, só conta.
func (r *relatorioImportacao) falhou(f falhaImportacao) {
	r.FalhasTotal++
	r.impede = r.impede || (seguraMarco[f.Tipo] && !f.semPerda)
	if len(r.Falhas) < maxFalhasRelatorio {
		r.Falhas = append(r.Falhas, f)
	}
}

// apontarEntrou põe uma vez no relatório o item que entrou sem uma parte. Não segura o marco, e a lista da tarefa é relida
// inteira na próxima rodada, para a linha voltar enquanto o item estiver assim (spec 102, cenários 17, 21 e 23).
func apontarEntrou(e *execucao, f falhaImportacao) {
	if lista := e.conferido.tarefas[f.TarefaIDExterno].onde.Lista; lista != "" {
		e.relerInteira(lista)
	}
	if slices.ContainsFunc(e.relatorio.Falhas, func(j falhaImportacao) bool {
		return j.Tipo == f.Tipo && j.IDExterno == f.IDExterno && j.Motivo == f.Motivo
	}) {
		return
	}
	f.semPerda = true
	f.Nome, _ = CortarRunas(f.Nome, maxNomeNoRelatorio)
	e.relatorio.falhou(f)
}

// apontarCorte aponta o texto que passa do limite do NM e por isso entrou cortado.
func apontarCorte(e *execucao, f falhaImportacao, texto string, limite int) {
	if _, cortado := CortarRunas(textoLimpo(texto), limite); cortado {
		f.Motivo = fmt.Sprintf(motivoCortado, limite)
		apontarEntrou(e, f)
	}
}

// semPar registra a pessoa uma vez só (pelo e-mail, ou pelo nome sem e-mail).
func (r *relatorioImportacao) semPar(p pessoaSemPar) {
	for _, j := range r.PessoasSemPar {
		if j.Email == p.Email && (p.Email != "" || j.Nome == p.Nome) {
			return
		}
	}
	if len(r.PessoasSemPar) < maxListaRelatorio {
		r.PessoasSemPar = append(r.PessoasSemPar, p)
	}
}

// campoSemTipo registra o campo de tipo sem par uma vez só.
func (r *relatorioImportacao) campoSemTipo(c campoSemPar) {
	for _, j := range r.CamposSemPar {
		if j == c {
			return
		}
	}
	if len(r.CamposSemPar) < maxListaRelatorio {
		r.CamposSemPar = append(r.CamposSemPar, c)
	}
}
