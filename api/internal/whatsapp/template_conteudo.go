package whatsapp

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// placeholder é {{1}} ou {{nome}}: a Meta aceita letras minúsculas, dígitos e _ (spec 009, item 5).
var placeholder = regexp.MustCompile(`\{\{(\w+)\}\}`)

// Variavel é um parâmetro do corpo, derivado do próprio template e nunca digitado (spec 009, item 7).
type Variavel struct {
	Nome    string `json:"nome"`
	Exemplo string `json:"exemplo,omitempty"`
}

// conteudoTemplate é o que a coluna componentes guarda: os components da Meta e o formato dos parâmetros,
// que muda o payload de envio (posicional manda só o texto; nomeado manda também o parameter_name).
type conteudoTemplate struct {
	ParameterFormat string           `json:"parameter_format,omitempty"`
	Components      []componenteMeta `json:"components"`
}

type componenteMeta struct {
	Type    string          `json:"type"`
	Format  string          `json:"format,omitempty"`
	Text    string          `json:"text,omitempty"`
	Example json.RawMessage `json:"example,omitempty"`
	Buttons []botaoMeta     `json:"buttons,omitempty"`
	Cards   json.RawMessage `json:"cards,omitempty"`
	// add_security_recommendation e afins do template de autenticação ficam fora: não os usamos.
}

type botaoMeta struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Derivado é o que a tela e o envio leem do template.
type Derivado struct {
	Texto     string
	Variaveis []Variavel
	Nomeado   bool
	Suportado bool // false: cabeçalho de mídia ou com variável, botão com parâmetro ou carrossel (spec 009, fora do escopo)
}

// derivar lê o corpo e as variáveis dos components, na ordem em que aparecem.
func derivar(c conteudoTemplate) Derivado {
	d := Derivado{Nomeado: c.ParameterFormat == "NAMED", Suportado: true}
	for _, comp := range c.Components {
		switch strings.ToUpper(comp.Type) {
		case "BODY":
			d.Texto = comp.Text
			d.Variaveis = variaveisDoCorpo(comp, d.Nomeado)
		case "HEADER":
			if f := strings.ToUpper(comp.Format); (f != "" && f != "TEXT") || placeholder.MatchString(comp.Text) {
				d.Suportado = false
			}
		case "BUTTONS":
			for _, b := range comp.Buttons {
				if t := strings.ToUpper(b.Type); t == "COPY_CODE" || placeholder.MatchString(b.URL) {
					d.Suportado = false
				}
			}
		case "CAROUSEL":
			d.Suportado = false
		}
	}
	return d
}

func variaveisDoCorpo(corpo componenteMeta, nomeado bool) []Variavel {
	exemplos := exemplosDoCorpo(corpo.Example, nomeado)
	var vars []Variavel
	vistos := map[string]bool{}
	for _, m := range placeholder.FindAllStringSubmatch(corpo.Text, -1) {
		if vistos[m[1]] {
			continue
		}
		vistos[m[1]] = true
		vars = append(vars, Variavel{Nome: m[1], Exemplo: exemplos[m[1]]})
	}
	return vars
}

// exemplosDoCorpo: posicional traz body_text [[ex1, ex2]]; nomeado traz body_text_named_params [{param_name, example}].
func exemplosDoCorpo(bruto json.RawMessage, nomeado bool) map[string]string {
	saida := map[string]string{}
	var ex struct {
		BodyText [][]string `json:"body_text"`
		Nomeados []struct {
			Nome    string `json:"param_name"`
			Exemplo string `json:"example"`
		} `json:"body_text_named_params"`
	}
	if json.Unmarshal(bruto, &ex) != nil { // sem exemplo ou formato novo: a tela mostra sem exemplo
		return saida
	}
	if nomeado {
		for _, n := range ex.Nomeados {
			saida[n.Nome] = n.Exemplo
		}
	} else if len(ex.BodyText) > 0 {
		for i, v := range ex.BodyText[0] {
			saida[fmt.Sprint(i+1)] = v
		}
	}
	return saida
}

// hashDoContrato muda quando o template muda de forma; derivado do conteúdo, nunca redigitado.
func hashDoContrato(bruto []byte) string {
	soma := sha256.Sum256(bruto)
	return hex.EncodeToString(soma[:])
}
