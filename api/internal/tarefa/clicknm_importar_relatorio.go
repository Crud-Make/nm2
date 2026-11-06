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
}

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

// aindaNaoImportado conta o que o ClickNM ainda não tem (055-G e 055-H).
type aindaNaoImportado struct {
	TempoLancado int `json:"tempoLancado"`
	Metas        int `json:"metas"`
}

// relatorioImportacao é o RelatorioImportacao do contrato, gravado a cada passo junto do cursor.
type relatorioImportacao struct {
	Contagens         map[string]*contagemRelatorio `json:"contagens"`
	Falhas            []falhaImportacao             `json:"falhas"`
	FalhasTotal       int                           `json:"falhasTotal"`
	PessoasSemPar     []pessoaSemPar                `json:"pessoasSemPar"`
	CamposSemPar      []campoSemPar                 `json:"camposSemPar"`
	Automacoes        []string                      `json:"automacoes"`
	AindaNaoImportado aindaNaoImportado             `json:"aindaNaoImportado"`
}

func novoRelatorio() *relatorioImportacao {
	return &relatorioImportacao{
		Contagens: map[string]*contagemRelatorio{}, Falhas: []falhaImportacao{},
		PessoasSemPar: []pessoaSemPar{}, CamposSemPar: []campoSemPar{}, Automacoes: []string{},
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
