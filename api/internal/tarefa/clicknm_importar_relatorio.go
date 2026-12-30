package tarefa

// Tetos das listas do relatório (RelatorioImportacao do contrato): o que passa só conta.
const (
	maxFalhasRelatorio = 1000
	maxListaRelatorio  = 500
)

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
