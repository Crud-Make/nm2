package tarefa

import (
	"errors"
	"time"
)

// Formulários do ClickNM (spec 055-F, corte F1): a pergunta, a config e o formulário como o contrato devolve.

// OrigemFormulario é a origem da tarefa criada pelo envio da página pública; a fonte do evento é a mesma palavra.
const OrigemFormulario = "formulario"

// FonteFormulario é a fonte do tarefa.criada.v1 do envio, para a automação filtrar (spec 055-E1).
const FonteFormulario Fonte = "formulario"

// Tipos de pergunta (TipoPerguntaFormulario do contrato).
const (
	perguntaTextoCurto     = "texto_curto"
	perguntaTextoLongo     = "texto_longo"
	perguntaData           = "data"
	perguntaEscolhaUnica   = "escolha_unica"
	perguntaVariasEscolhas = "varias_escolhas"
	perguntaNumero         = "numero"
	perguntaEmail          = "email"
	perguntaTelefone       = "telefone"
	perguntaInformacao     = "informacao"
	perguntaArquivo        = "arquivo"
	perguntaAssinatura     = "assinatura"
	perguntaPessoas        = "pessoas"
)

// Destinos fixos da resposta na tarefa; o campo personalizado vem como campo:<id>.
const (
	destinoNome       = "nome"
	destinoDescricao  = "descricao"
	destinoPrazo      = "prazo"
	destinoPrioridade = "prioridade"
)

// ErrFormularioNaoEncontrado vira 404: inexistente, apagado, de outro escritório ou, na página pública, despublicado.
var ErrFormularioNaoEncontrado = errors.New("formulário não encontrado")

const tituloFormularioNaoEncontrado = "Formulário não encontrado"

// MostrarSe mostra a pergunta só quando a pergunta anterior de escolha tem a opção igual.
type MostrarSe struct {
	PerguntaID string `json:"perguntaId"`
	Igual      string `json:"igual"`
}

// PerguntaFormulario é a pergunta do formulário; o id vem da tela e é único no formulário.
type PerguntaFormulario struct {
	ID          string     `json:"id"`
	Tipo        string     `json:"tipo"`
	Titulo      string     `json:"titulo"`
	Ajuda       string     `json:"ajuda,omitempty"`
	Obrigatoria bool       `json:"obrigatoria"`
	Opcoes      []string   `json:"opcoes,omitempty"`
	Destino     string     `json:"destino,omitempty"`
	MostrarSe   *MostrarSe `json:"mostrarSe,omitempty"`
	Pagina      int        `json:"pagina"`
	Varias      bool       `json:"varias,omitempty"`
}

// CapaFormulario é a capa da página; o imagemId fica no banco e não sai na resposta (só muda por POST e DELETE .../capa).
type CapaFormulario struct {
	Titulo    string `json:"titulo,omitempty"`
	Subtitulo string `json:"subtitulo,omitempty"`
	ImagemID  string `json:"imagemId,omitempty"`
	// TemImagem é calculado na resposta do gestor (formularioDe); nunca lido do corpo do POST/PATCH.
	TemImagem bool `json:"temImagem,omitempty"`
}

// TemaFormulario são as cores da página; vazio é o tema padrão do NM.
type TemaFormulario struct {
	CorPrimaria string `json:"corPrimaria,omitempty"`
	CorFundo    string `json:"corFundo,omitempty"`
}

// ConfigFormulario é o que a tarefa criada recebe e os textos da página.
type ConfigFormulario struct {
	ResponsavelIDs       []string        `json:"responsavelIds"`
	TipoID               string          `json:"tipoId,omitempty"`
	StatusID             string          `json:"statusId,omitempty"`
	RespostasNaDescricao bool            `json:"respostasNaDescricao"`
	TextoBotao           string          `json:"textoBotao"`
	MensagemFinal        string          `json:"mensagemFinal"`
	RedirecionarPara     string          `json:"redirecionarPara,omitempty"`
	PermitirReenviar     bool            `json:"permitirReenviar"`
	Capa                 *CapaFormulario `json:"capa,omitempty"`
	Tema                 *TemaFormulario `json:"tema,omitempty"`
	CaptchaLigado        bool            `json:"captchaLigado"`
	EscondeMarca         bool            `json:"escondeMarca"`
}

// configPadrao é a config do formulário criado sem config.
func configPadrao() ConfigFormulario {
	return ConfigFormulario{ResponsavelIDs: []string{}, RespostasNaDescricao: true, TextoBotao: "Enviar",
		MensagemFinal: "Recebemos a sua resposta. Obrigado!"}
}

// Formulario é o schema Formulario.
type Formulario struct {
	ID           string               `json:"id"`
	ListaID      string               `json:"listaId"`
	Nome         string               `json:"nome"`
	Descricao    string               `json:"descricao,omitempty"`
	Perguntas    []PerguntaFormulario `json:"perguntas"`
	Config       ConfigFormulario     `json:"config"`
	Token        string               `json:"token"`
	Publicado    bool                 `json:"publicado"`
	PublicadoEm  *time.Time           `json:"publicadoEm,omitempty"`
	CriadoPor    *Responsavel         `json:"criadoPor,omitempty"`
	CriadoEm     time.Time            `json:"criadoEm"`
	AtualizadoEm time.Time            `json:"atualizadoEm"`
}

// PerguntaPublica é a pergunta sem o destino, como a página pública recebe; a de pessoas leva a equipe ativa.
type PerguntaPublica struct {
	ID               string        `json:"id"`
	Tipo             string        `json:"tipo"`
	Titulo           string        `json:"titulo"`
	Ajuda            string        `json:"ajuda,omitempty"`
	Obrigatoria      bool          `json:"obrigatoria"`
	Opcoes           []string      `json:"opcoes,omitempty"`
	MostrarSe        *MostrarSe    `json:"mostrarSe,omitempty"`
	Pagina           int           `json:"pagina"`
	Varias           bool          `json:"varias,omitempty"`
	PessoasElegiveis []Responsavel `json:"pessoasElegiveis,omitempty"`
}

// CapaPublica é a capa sem o id da mídia: a imagem sai em GET .../capa.
type CapaPublica struct {
	Titulo    string `json:"titulo,omitempty"`
	Subtitulo string `json:"subtitulo,omitempty"`
	TemImagem bool   `json:"temImagem"`
}

// FormularioPublico é o schema FormularioPublico: nada de id de escritório, lista ou mídia; da equipe, só id e nome.
type FormularioPublico struct {
	Nome          string            `json:"nome"`
	Descricao     string            `json:"descricao,omitempty"`
	Perguntas     []PerguntaPublica `json:"perguntas"`
	TextoBotao    string            `json:"textoBotao"`
	Capa          *CapaPublica      `json:"capa,omitempty"`
	Tema          *TemaFormulario   `json:"tema,omitempty"`
	CaptchaLigado bool              `json:"captchaLigado"`
	EscondeMarca  bool              `json:"escondeMarca"`
}

// RespostaEnvio é o schema RespostaEnvioFormulario: nunca o id da tarefa.
type RespostaEnvio struct {
	MensagemFinal    string `json:"mensagemFinal"`
	RedirecionarPara string `json:"redirecionarPara,omitempty"`
	PermitirReenviar bool   `json:"permitirReenviar"`
}

// publico tira o destino de cada pergunta e o id da imagem da capa; a pergunta de pessoas recebe a equipe.
func publico(nome, descricao string, ps []PerguntaFormulario, cfg ConfigFormulario, equipe []Responsavel) FormularioPublico {
	saida := make([]PerguntaPublica, len(ps))
	for i, p := range ps {
		saida[i] = PerguntaPublica{ID: p.ID, Tipo: p.Tipo, Titulo: p.Titulo, Ajuda: p.Ajuda, Obrigatoria: p.Obrigatoria,
			Opcoes: p.Opcoes, MostrarSe: p.MostrarSe, Pagina: p.Pagina, Varias: p.Varias}
		if p.Tipo == perguntaPessoas {
			saida[i].PessoasElegiveis = equipe
		}
	}
	f := FormularioPublico{Nome: nome, Descricao: descricao, Perguntas: saida, TextoBotao: cfg.TextoBotao, Tema: cfg.Tema,
		CaptchaLigado: cfg.CaptchaLigado, EscondeMarca: cfg.EscondeMarca}
	if c := cfg.Capa; c != nil {
		f.Capa = &CapaPublica{Titulo: c.Titulo, Subtitulo: c.Subtitulo, TemImagem: c.ImagemID != ""}
	}
	return f
}

// respostaDoEnvio é o que a página mostra depois do envio (o verdadeiro e o da isca são iguais).
func respostaDoEnvio(cfg ConfigFormulario) RespostaEnvio {
	return RespostaEnvio{MensagemFinal: cfg.MensagemFinal, RedirecionarPara: cfg.RedirecionarPara, PermitirReenviar: cfg.PermitirReenviar}
}
