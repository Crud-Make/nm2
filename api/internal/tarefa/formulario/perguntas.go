package formulario

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Conferência das perguntas sem banco (spec 055-F): o 422 traz o caminho no detail (perguntas[2].destino).

const (
	maxPerguntas = 50
	maxPagina    = 9
)

var (
	idPergunta     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
	destinoCampo   = regexp.MustCompile(`^campo:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	tiposPergunta  = []string{perguntaTextoCurto, perguntaTextoLongo, perguntaData, perguntaEscolhaUnica, perguntaVariasEscolhas, perguntaNumero, perguntaEmail, perguntaTelefone, perguntaInformacao, perguntaArquivo, perguntaAssinatura, perguntaPessoas}
	rotulosPrior   = map[string]string{"Baixa": "baixa", "Média": "media", "Alta": "alta", "Urgente": "urgente"}
	destinosFixos  = map[string][]string{destinoNome: {perguntaTextoCurto}, destinoDescricao: {perguntaTextoCurto, perguntaTextoLongo}, destinoPrazo: {perguntaData}, destinoPrioridade: {perguntaEscolhaUnica}}
	unicoNoDestino = map[string]bool{destinoNome: true, destinoPrazo: true, destinoPrioridade: true}
)

// Títulos do 422 das perguntas.
const (
	tituloPerguntaInvalida = "Pergunta inválida"
	tituloDestinoInvalido  = "Destino incompatível com a pergunta"
	tituloDestinoRepetido  = "Só uma pergunta pode ir para este destino"
	tituloNomeObrigatorio  = "A pergunta do nome da tarefa tem que ser obrigatória"
	tituloMostrarSe        = "A condição tem que ser sobre uma pergunta de escolha anterior"
	tituloOpcoes           = "Opções inválidas"
	tituloArquivoDemais    = "No máximo 5 perguntas de Arquivo ou Assinatura (é o que o envio aceita)"
)

func caminhoPergunta(i int, campo string) string { return fmt.Sprintf("perguntas[%d].%s", i, campo) }

func textoEntre(s string, minimo, maximo int) bool {
	n := utf8.RuneCountInString(s)
	return n >= minimo && n <= maximo && !tarefa.TemNUL(s)
}

// conferirPerguntas normaliza (apara textos, tira opções e destino de quem não usa) e confere as regras sem banco.
func conferirPerguntas(ps []PerguntaFormulario) ([]PerguntaFormulario, error) {
	if len(ps) > maxPerguntas {
		return nil, tarefa.ErroConfig("perguntas", tituloPerguntaInvalida)
	}
	if contarArquivos(ps) > maxArquivosEnvio {
		return nil, tarefa.ErroConfig("perguntas", tituloArquivoDemais)
	}
	saida := make([]PerguntaFormulario, len(ps))
	vistos, destinos := map[string]int{}, map[string]bool{}
	for i, p := range ps {
		p, err := normalizarPergunta(i, p)
		if err != nil {
			return nil, err
		}
		if _, repetida := vistos[p.ID]; repetida {
			return nil, tarefa.ErroConfig(caminhoPergunta(i, "id"), tituloPerguntaInvalida)
		}
		if err := conferirDestinoFixo(i, p, destinos); err != nil {
			return nil, err
		}
		if err := conferirMostrarSe(i, p, saida, vistos); err != nil {
			return nil, err
		}
		vistos[p.ID], saida[i] = i, p
	}
	return saida, nil
}

func normalizarPergunta(i int, p PerguntaFormulario) (PerguntaFormulario, error) {
	p.Titulo, p.Ajuda = strings.TrimSpace(p.Titulo), strings.TrimSpace(p.Ajuda)
	switch {
	case !idPergunta.MatchString(p.ID):
		return p, tarefa.ErroConfig(caminhoPergunta(i, "id"), tituloPerguntaInvalida)
	case !slices.Contains(tiposPergunta, p.Tipo):
		return p, tarefa.ErroConfig(caminhoPergunta(i, "tipo"), tituloPerguntaInvalida)
	case !textoEntre(p.Titulo, 1, 200):
		return p, tarefa.ErroConfig(caminhoPergunta(i, "titulo"), tituloPerguntaInvalida)
	case !textoEntre(p.Ajuda, 0, 500):
		return p, tarefa.ErroConfig(caminhoPergunta(i, "ajuda"), tituloPerguntaInvalida)
	case p.Pagina < 0 || p.Pagina > maxPagina:
		return p, tarefa.ErroConfig(caminhoPergunta(i, "pagina"), tituloPerguntaInvalida)
	}
	p.Varias = p.Varias && p.Tipo == perguntaPessoas
	if !deEscolha(p.Tipo) {
		p.Opcoes = nil
	} else if !opcoesValidas(p.Opcoes) {
		return p, tarefa.ErroConfig(caminhoPergunta(i, "opcoes"), tituloOpcoes)
	}
	if p.Tipo == perguntaInformacao {
		p.Obrigatoria = false
		if p.Destino != "" {
			return p, tarefa.ErroConfig(caminhoPergunta(i, "destino"), tituloDestinoInvalido)
		}
	}
	return p, nil
}

func deEscolha(tipo string) bool {
	return tipo == perguntaEscolhaUnica || tipo == perguntaVariasEscolhas
}

func opcoesValidas(os []string) bool {
	if len(os) < 1 || len(os) > 50 {
		return false
	}
	vistas := map[string]bool{}
	for _, o := range os {
		if !textoEntre(o, 1, 200) || strings.TrimSpace(o) != o || vistas[o] {
			return false
		}
		vistas[o] = true
	}
	return true
}

// conferirDestinoFixo confere nome, descrição, prazo, prioridade e o formato do campo:<id>, e a repetição de destino.
func conferirDestinoFixo(i int, p PerguntaFormulario, destinos map[string]bool) error {
	if p.Destino == "" {
		return nil
	}
	caminho := caminhoPergunta(i, "destino")
	tipos, fixo := destinosFixos[p.Destino]
	switch {
	case !fixo && !destinoCampo.MatchString(p.Destino):
		return tarefa.ErroConfig(caminho, tituloDestinoInvalido)
	case fixo && !slices.Contains(tipos, p.Tipo):
		return tarefa.ErroConfig(caminho, tituloDestinoInvalido)
	case p.Destino == destinoPrioridade && !opcoesDePrioridade(p.Opcoes):
		return tarefa.ErroConfig(caminho, tituloDestinoInvalido)
	case destinos[p.Destino] && (unicoNoDestino[p.Destino] || !fixo):
		return tarefa.ErroConfig(caminho, tituloDestinoRepetido)
	case p.Destino == destinoNome && !p.Obrigatoria:
		return tarefa.ErroConfig(caminhoPergunta(i, "obrigatoria"), tituloNomeObrigatorio)
	case p.Destino == destinoNome && p.MostrarSe != nil:
		return tarefa.ErroConfig(caminhoPergunta(i, "mostrarSe"), tituloNomeObrigatorio)
	}
	destinos[p.Destino] = true
	return nil
}

func opcoesDePrioridade(os []string) bool {
	for _, o := range os {
		if _, ok := rotulosPrior[o]; !ok {
			return false
		}
	}
	return true
}

// conferirMostrarSe: a condição aponta uma pergunta anterior de escolha e uma opção dela.
func conferirMostrarSe(i int, p PerguntaFormulario, anteriores []PerguntaFormulario, vistos map[string]int) error {
	if p.MostrarSe == nil {
		return nil
	}
	j, ok := vistos[p.MostrarSe.PerguntaID]
	if !ok || !deEscolha(anteriores[j].Tipo) || !slices.Contains(anteriores[j].Opcoes, p.MostrarSe.Igual) {
		return tarefa.ErroConfig(caminhoPergunta(i, "mostrarSe"), tituloMostrarSe)
	}
	return nil
}
