package tarefa

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Conferência das respostas do envio contra as perguntas (spec 055-F): o 422 traz o id da pergunta no detail; a
// pergunta escondida pelo mostrarSe não é exigida e a resposta dela é descartada.

// Títulos do 422 do envio.
const (
	tituloRespostaObrigatoria = "Resposta obrigatória"
	tituloRespostaInvalida    = "Resposta inválida"
	tituloOpcaoInvalida       = "Opção inválida"
	tituloEmailInvalido       = "E-mail inválido"
	tituloDataInvalida        = "Data inválida"
	tituloPerguntaDesconhec   = "Pergunta desconhecida"
	tituloTelefoneInvalido    = "Telefone inválido: use DDD e número, como (11) 99999-0000, ou o código do país com +"
)

var telefoneLivre = regexp.MustCompile(`^[0-9+() .-]{8,40}$`)

// RespostaEnviada é um item de respostas[] do EnvioFormulario.
type RespostaEnviada struct {
	PerguntaID string          `json:"perguntaId"`
	Valor      json.RawMessage `json:"valor"`
}

// EnvioFormulario é o corpo do POST público.
type EnvioFormulario struct {
	Respostas []RespostaEnviada `json:"respostas"`
	Isca      string            `json:"nm_hp_x"`
}

// resposta é a resposta conferida: o texto (escolha única, data AAAA-MM-DD), o número ou as opções marcadas.
type resposta struct {
	texto  string
	numero float64
	opcoes []string
	data   time.Time
}

func recusaResposta(id, titulo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo, Detalhe: id}
}

// conferirRespostas devolve as respostas das perguntas visíveis, por id da pergunta.
func conferirRespostas(ps []PerguntaFormulario, rs []RespostaEnviada) (map[string]resposta, error) {
	brutas := make(map[string]json.RawMessage, len(rs))
	for _, r := range rs {
		_, repetida := brutas[r.PerguntaID]
		existe := slices.ContainsFunc(ps, func(p PerguntaFormulario) bool { return p.ID == r.PerguntaID })
		if repetida || !existe {
			return nil, recusaResposta(r.PerguntaID, tituloPerguntaDesconhec)
		}
		brutas[r.PerguntaID] = r.Valor
	}
	saida := map[string]resposta{}
	for _, p := range ps {
		if p.Tipo == perguntaInformacao || !perguntaVisivel(p, saida) {
			continue
		}
		bruto := brutas[p.ID]
		if vazia(bruto) {
			if p.Obrigatoria {
				return nil, recusaResposta(p.ID, tituloRespostaObrigatoria)
			}
			continue
		}
		r, titulo := lerResposta(p, bruto)
		if titulo != "" {
			return nil, recusaResposta(p.ID, titulo)
		}
		saida[p.ID] = r
	}
	return saida, nil
}

// perguntaVisivel: sem condição, sempre; com condição, só se a pergunta referida foi respondida com a opção.
func perguntaVisivel(p PerguntaFormulario, respondidas map[string]resposta) bool {
	if p.MostrarSe == nil {
		return true
	}
	r, ok := respondidas[p.MostrarSe.PerguntaID]
	return ok && (r.texto == p.MostrarSe.Igual || slices.Contains(r.opcoes, p.MostrarSe.Igual))
}

// vazia: ausente, null, texto só de espaço ou lista vazia contam como sem resposta.
func vazia(bruto json.RawMessage) bool {
	b := bytes.TrimSpace(bruto)
	if len(b) == 0 || string(b) == "null" || string(b) == "[]" {
		return true
	}
	var s string
	return json.Unmarshal(b, &s) == nil && strings.TrimSpace(s) == ""
}

// lerResposta confere a resposta pelo tipo; o título vazio é a resposta boa.
func lerResposta(p PerguntaFormulario, bruto json.RawMessage) (resposta, string) {
	if p.Tipo == perguntaNumero {
		var f float64
		if json.Unmarshal(bruto, &f) != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return resposta{}, tituloRespostaInvalida
		}
		return resposta{numero: f, texto: json.Number(strings.TrimSpace(string(bruto))).String()}, ""
	}
	if p.Tipo == perguntaVariasEscolhas {
		var os []string
		if json.Unmarshal(bruto, &os) != nil || len(os) > 50 {
			return resposta{}, tituloRespostaInvalida
		}
		for i, o := range os {
			if !slices.Contains(p.Opcoes, o) || slices.Contains(os[:i], o) {
				return resposta{}, tituloOpcaoInvalida
			}
		}
		return resposta{opcoes: os}, ""
	}
	var s string
	// o jsonb do Postgres recusa o \u0000: sem esta guarda, o envio daria 500 ao gravar a descrição
	if json.Unmarshal(bruto, &s) != nil || strings.ContainsRune(s, 0) {
		return resposta{}, tituloRespostaInvalida
	}
	return lerTexto(p, strings.TrimSpace(s))
}

func lerTexto(p PerguntaFormulario, s string) (resposta, string) {
	r := resposta{texto: s}
	switch p.Tipo {
	case perguntaTextoCurto:
		return r, tituloSe(!textoEntre(s, 1, 500), tituloRespostaInvalida)
	case perguntaTextoLongo:
		return r, tituloSe(!textoEntre(s, 1, 5000), tituloRespostaInvalida)
	case perguntaEscolhaUnica:
		return r, tituloSe(!slices.Contains(p.Opcoes, s), tituloOpcaoInvalida)
	case perguntaEmail:
		a, err := mail.ParseAddress(s)
		return r, tituloSe(err != nil || a.Name != "" || a.Address != s || len(s) > 254, tituloEmailInvalido)
	case perguntaTelefone:
		return r, tituloSe(!telefoneLivre.MatchString(s), tituloRespostaInvalida)
	case perguntaData:
		d, err := time.ParseInLocation(time.DateOnly, s, FusoSP)
		r.data = d
		return r, tituloSe(err != nil, tituloDataInvalida)
	}
	return r, tituloRespostaInvalida
}

func tituloSe(recusa bool, titulo string) string {
	if recusa {
		return titulo
	}
	return ""
}
