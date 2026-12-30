package tarefa

// Regras da fase vinculos (VinculosImportacao.porRegra do contrato, spec 100).
const (
	regraDocumento   = "documento"
	regraNomeTarefa  = "nomeTarefa"
	regraNomeLista   = "nomeLista"
	regraTarefaPai   = "tarefaPai"
	regraPastaCriada = "pastaCriada"
)

// porRegraVinculos é o VinculosImportacao.porRegra do contrato.
type porRegraVinculos struct {
	Documento   int `json:"documento"`
	NomeTarefa  int `json:"nomeTarefa"`
	NomeLista   int `json:"nomeLista"`
	TarefaPai   int `json:"tarefaPai"`
	PastaCriada int `json:"pastaCriada"`
}

// tarefaSemCliente é o item de VinculosImportacao.semCliente: sem o nome dos candidatos.
type tarefaSemCliente struct {
	IDExterno  string `json:"idExterno"`
	Nome       string `json:"nome"`
	Motivo     string `json:"motivo"`
	Candidatos int    `json:"candidatos"`
}

// docSemPasta é o item de VinculosImportacao.docsSemPasta.
type docSemPasta struct {
	Nome string `json:"nome"`
	URL  string `json:"url"`
}

// vinculosImportacao é o VinculosImportacao do contrato.
type vinculosImportacao struct {
	PorRegra        porRegraVinculos   `json:"porRegra"`
	AnexosNaPasta   int                `json:"anexosNaPasta"`
	AnexosRetidos   int                `json:"anexosRetidos"`
	DocsNaPasta     int                `json:"docsNaPasta"`
	DocsSemCliente  int                `json:"docsSemCliente"`
	DocsRetidos     int                `json:"docsRetidos"`
	DocsSemPasta    []docSemPasta      `json:"docsSemPasta,omitempty"`
	SemCliente      []tarefaSemCliente `json:"semCliente"`
	SemClienteTotal int                `json:"semClienteTotal"`
}

// vinculos devolve o bloco do relatório, criado na primeira vez.
func (r *relatorioImportacao) vinculos() *vinculosImportacao {
	if r.Vinculos == nil {
		r.Vinculos = &vinculosImportacao{SemCliente: []tarefaSemCliente{}}
	}
	return r.Vinculos
}

// ligou conta a tarefa ligada pela regra.
func (r *relatorioImportacao) ligou(regra string) {
	p := &r.vinculos().PorRegra
	switch regra {
	case regraDocumento:
		p.Documento++
	case regraNomeTarefa:
		p.NomeTarefa++
	case regraNomeLista:
		p.NomeLista++
	case regraTarefaPai:
		p.TarefaPai++
	case regraPastaCriada:
		p.PastaCriada++
	}
}

// semCliente registra a tarefa que ficou sem cliente; passa de 1000, só conta.
func (r *relatorioImportacao) semCliente(t tarefaSemCliente) {
	v := r.vinculos()
	v.SemClienteTotal++
	if len(v.SemCliente) < maxFalhasRelatorio {
		v.SemCliente = append(v.SemCliente, t)
	}
}

// somarAnexosNaPasta soma os anexos novos que entraram numa pasta.
func (r *relatorioImportacao) somarAnexosNaPasta(n int) { r.vinculos().AnexosNaPasta += n }

// somarAnexosRetidos soma os anexos que ficaram só na tarefa, porque o espaço dela é fechado no NM.
func (r *relatorioImportacao) somarAnexosRetidos(n int) { r.vinculos().AnexosRetidos += n }

// somarDocNaPasta conta uma página de Doc que entrou na pasta de um cliente (fase docs).
func (r *relatorioImportacao) somarDocNaPasta() { r.vinculos().DocsNaPasta++ }

// somarDocSemCliente conta uma página de Doc guardada sem pasta (fase docs).
func (r *relatorioImportacao) somarDocSemCliente() { r.vinculos().DocsSemCliente++ }

// docSemPasta aponta o Doc guardado que não foi para a pasta de cliente nenhum; passa de 500, só conta (spec 102, cenário 18).
func (r *relatorioImportacao) docSemPasta(nome, url string) {
	r.somarDocSemCliente()
	if v := r.vinculos(); len(v.DocsSemPasta) < maxListaRelatorio {
		v.DocsSemPasta = append(v.DocsSemPasta, docSemPasta{Nome: nome, URL: url})
	}
}

// somarDocsRetidos soma os Docs que não foram guardados, porque o espaço deles é fechado no NM.
func (r *relatorioImportacao) somarDocsRetidos(n int) { r.vinculos().DocsRetidos += n }
