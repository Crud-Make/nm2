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
}

// ConfigFormulario é o que a tarefa criada recebe e os textos da página.
type ConfigFormulario struct {
	ResponsavelIDs       []string `json:"responsavelIds"`
	TipoID               string   `json:"tipoId,omitempty"`
	StatusID             string   `json:"statusId,omitempty"`
	RespostasNaDescricao bool     `json:"respostasNaDescricao"`
	TextoBotao           string   `json:"textoBotao"`
	MensagemFinal        string   `json:"mensagemFinal"`
	RedirecionarPara     string   `json:"redirecionarPara,omitempty"`
	PermitirReenviar     bool     `json:"permitirReenviar"`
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

// PerguntaPublica é a pergunta sem o destino, como a página pública recebe.
type PerguntaPublica struct {
	ID          string     `json:"id"`
	Tipo        string     `json:"tipo"`
	Titulo      string     `json:"titulo"`
	Ajuda       string     `json:"ajuda,omitempty"`
	Obrigatoria bool       `json:"obrigatoria"`
	Opcoes      []string   `json:"opcoes,omitempty"`
	MostrarSe   *MostrarSe `json:"mostrarSe,omitempty"`
}

// FormularioPublico é o schema FormularioPublico: nada de id de escritório, lista ou pessoa.
type FormularioPublico struct {
	Nome       string            `json:"nome"`
	Descricao  string            `json:"descricao,omitempty"`
	Perguntas  []PerguntaPublica `json:"perguntas"`
	TextoBotao string            `json:"textoBotao"`
}

// RespostaEnvio é o schema RespostaEnvioFormulario: nunca o id da tarefa.
type RespostaEnvio struct {
	MensagemFinal    string `json:"mensagemFinal"`
	RedirecionarPara string `json:"redirecionarPara,omitempty"`
	PermitirReenviar bool   `json:"permitirReenviar"`
}

// publico tira o destino de cada pergunta.
func publico(nome, descricao string, ps []PerguntaFormulario, cfg ConfigFormulario) FormularioPublico {
	saida := make([]PerguntaPublica, len(ps))
	for i, p := range ps {
		saida[i] = PerguntaPublica{ID: p.ID, Tipo: p.Tipo, Titulo: p.Titulo, Ajuda: p.Ajuda, Obrigatoria: p.Obrigatoria,
			Opcoes: p.Opcoes, MostrarSe: p.MostrarSe}
	}
	return FormularioPublico{Nome: nome, Descricao: descricao, Perguntas: saida, TextoBotao: cfg.TextoBotao}
}

// respostaDoEnvio é o que a página mostra depois do envio (o verdadeiro e o da isca são iguais).
func respostaDoEnvio(cfg ConfigFormulario) RespostaEnvio {
	return RespostaEnvio{MensagemFinal: cfg.MensagemFinal, RedirecionarPara: cfg.RedirecionarPara, PermitirReenviar: cfg.PermitirReenviar}
}
