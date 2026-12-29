package orquestrador

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const (
	maxBuscas     = 2
	maxRunasBusca = 200
)

var errSemJSON = errors.New("classificador: resposta sem objeto JSON")

// escolha é o que o classificador diz da última mensagem: a área e os outros jeitos de buscá-la (spec 104).
type escolha struct {
	dominio   string
	principal string // com o coordenador, a área que mais responde sozinha (spec 109)
	acao      bool   // com o coordenador, a pessoa pediu uma ação nesta mensagem (spec 111)
	completa  string // a pergunta por inteiro, quando ela depende da conversa
	buscas    []string
	procura   bool   // mandou procurar no material: é pergunta, não só conversa (spec 113, item 4)
	tema      string // o que pesquisar na internet, ainda sem a limpeza (spec 107); vazio, não pesquisa
	juridico  bool   // só nos sites oficiais
}

// classificacao é o JSON do modelo; os outros campos vêm crus: lixo neles não pode derrubar o domínio.
type classificacao struct {
	Dominio   string          `json:"dominio"`
	Confianca float64         `json:"confianca"`
	Principal json.RawMessage `json:"principal"`
	Acao      json.RawMessage `json:"acao"`
	Continua  json.RawMessage `json:"continua"`
	Buscas    json.RawMessage `json:"buscas"`
	Juridico  json.RawMessage `json:"juridico"`
	Internet  json.RawMessage `json:"internet"`
}

// lerClassificacao lê o JSON da resposta. Com internet ou buscas, os últimos campos, quebrado (aspas soltas, texto
// cortado), vale o que veio antes dele.
func lerClassificacao(texto string) (classificacao, error) {
	var c classificacao
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 {
		return c, errSemJSON
	}
	err := io.ErrUnexpectedEOF // o JSON veio cortado
	if fim > ini {
		err = json.Unmarshal([]byte(texto[ini:fim+1]), &c)
	}
	if err == nil {
		return c, nil
	}
	for _, campo := range []string{`"internet"`, `"buscas"`} {
		if antes, _, tem := strings.Cut(texto[ini:], campo); tem {
			c = classificacao{}
			if json.Unmarshal([]byte(strings.TrimRight(antes, ", \t\r\n")+"}"), &c) == nil {
				return c, nil
			}
		}
	}
	return classificacao{}, fmt.Errorf("%w: %w", errSemJSON, err)
}

// escolha põe as reformulações válidas, ainda sem domínio aceito.
func (c classificacao) escolha(conversa []ia.Mensagem) escolha {
	e := escolha{dominio: dominioNenhum, buscas: buscasValidas(c.Buscas, conversa), procura: temBusca(c.Buscas)}
	if len(e.buscas) > 0 && len(conversa) > 1 && string(c.Continua) == "true" {
		e.completa = e.buscas[0]
	}
	if json.Unmarshal(c.Principal, &e.principal) != nil {
		e.principal = ""
	}
	if len(conversa) > 0 && json.Unmarshal(c.Internet, &e.tema) != nil {
		e.tema = ""
	}
	e.tema, e.juridico = strings.TrimSpace(e.tema), string(c.Juridico) != "false" // na dúvida, só site oficial
	return e
}

// temBusca diz se o classificador escreveu alguma busca, também a que não serve de reformulação (igual à pergunta).
func temBusca(cru json.RawMessage) bool {
	var textos []string
	_ = json.Unmarshal(cru, &textos) // tipo errado no meio fica vazio
	return slices.ContainsFunc(textos, func(t string) bool { return strings.TrimSpace(t) != "" })
}

// comNumero acha número, valor e ID: o que a reformulação não pode inventar (spec 104, item 4).
var comNumero = regexp.MustCompile(`[0-9a-z]*[0-9][0-9a-z]*`)

// buscasValidas lê as reformulações; tipo errado, texto vazio, longo demais, repetido, igual ao da pessoa ou com número
// que não está na conversa fica de fora, sem erro.
func buscasValidas(cru json.RawMessage, conversa []ia.Mensagem) []string {
	var itens []json.RawMessage
	if len(conversa) == 0 || json.Unmarshal(cru, &itens) != nil {
		return nil
	}
	var ditos []string
	for _, m := range conversa {
		ditos = append(ditos, comNumero.FindAllString(strings.ToLower(m.Texto), -1)...)
	}
	inventado := func(n string) bool { return !slices.Contains(ditos, n) }
	original, buscas := strings.TrimSpace(conversa[len(conversa)-1].Texto), []string(nil)
	for _, item := range itens {
		var t string
		if json.Unmarshal(item, &t) != nil {
			continue
		}
		t = strings.TrimSpace(t)
		igual := func(v string) bool { return strings.EqualFold(v, t) }
		if t == "" || utf8.RuneCountInString(t) > maxRunasBusca || igual(original) || slices.ContainsFunc(buscas, igual) ||
			slices.ContainsFunc(comNumero.FindAllString(strings.ToLower(t), -1), inventado) {
			continue
		}
		if buscas = append(buscas, t); len(buscas) == maxBuscas {
			break
		}
	}
	return buscas
}
