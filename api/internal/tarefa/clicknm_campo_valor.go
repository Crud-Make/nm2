package tarefa

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Valor do campo personalizado por tipo (spec 055-C, tabela "Tipos e valor"): o JSON que chega vira o JSON gravado ou
// o 422 com o campoId. Aqui só o formato; o que depende do banco fica em clicknm_campo_valor_banco.go.

const (
	tituloValorCampo     = "Valor inválido para o campo"
	tituloCampoCalculado = "Campo calculado não aceita valor"
	maxMoeda             = 1 << 53 // centavos que o JSON (número de ponto flutuante) guarda sem perder
)

var telefoneValido = regexp.MustCompile(`^\+[0-9]{8,15}$`)

// conferidor devolve o valor normalizado; nil com ok = limpar (lista de ids vazia), []pgtype.UUID = ids a conferir no
// banco.
type conferidor func(cfg ConfigCampo, bruto []byte) (valor any, ok bool)

var conferidores = map[string]conferidor{
	tipoCampoTexto: textoAte(2000), tipoCampoTextoLongo: textoAte(100000), tipoCampoNumero: numeroValido,
	tipoCampoMoeda: moedaValida, tipoCampoData: dataValida, tipoCampoListaSuspensa: opcaoValida,
	tipoCampoEtiquetas: etiquetasValidas, tipoCampoCaixa: caixaValida, tipoCampoEmail: emailValido,
	tipoCampoTelefone: telefoneOk, tipoCampoURL: urlValida, tipoCampoPessoas: pessoasValidas,
	tipoCampoArquivos: idsAte(20), tipoCampoAvaliacao: avaliacaoValida, tipoCampoProgresso: progressoManual,
	tipoCampoLocal: localValido, tipoCampoRelacao: idsAte(50),
}

// calculado: fórmula, votação e progresso fora do manual vêm prontos e não aceitam escrita.
func calculado(c CampoPersonalizado) bool {
	switch c.Tipo {
	case tipoCampoFormula, tipoCampoVotacao:
		return true
	case tipoCampoProgresso:
		return c.Config.Modo != "" && c.Config.Modo != "manual"
	}
	return false
}

func regraCampo(campoID, titulo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo, CampoID: campoID}
}

// ehNulo: ausente ou null limpa o valor.
func ehNulo(bruto []byte) bool {
	b := bytes.TrimSpace(bruto)
	return len(b) == 0 || string(b) == "null"
}

func textoValido(s string, maximo int) bool {
	n := utf8.RuneCountInString(s)
	return strings.TrimSpace(s) != "" && n <= maximo && !temNUL(s)
}

func textoAte(maximo int) conferidor {
	return func(_ ConfigCampo, bruto []byte) (any, bool) {
		var s string
		return s, json.Unmarshal(bruto, &s) == nil && textoValido(s, maximo)
	}
}

func numeroValido(_ ConfigCampo, bruto []byte) (any, bool) {
	var f float64
	return f, json.Unmarshal(bruto, &f) == nil && !math.IsInf(f, 0) && !math.IsNaN(f)
}

// inteiro recusa fração e expoente (1.0, 1e2) e o número entre aspas, que o json.Number aceitaria.
func inteiro(bruto []byte) (int64, bool) {
	var n json.Number
	if bytes.HasPrefix(bytes.TrimSpace(bruto), []byte(`"`)) || json.Unmarshal(bruto, &n) != nil {
		return 0, false
	}
	i, err := n.Int64()
	return i, err == nil
}

func inteiroEntre(bruto []byte, minimo, maximo int64) (any, bool) {
	i, ok := inteiro(bruto)
	return i, ok && i >= minimo && i <= maximo
}

func moedaValida(_ ConfigCampo, bruto []byte) (any, bool) {
	return inteiroEntre(bruto, -maxMoeda, maxMoeda)
}

func avaliacaoValida(cfg ConfigCampo, bruto []byte) (any, bool) {
	maximo := 5
	if cfg.Maximo != nil {
		maximo = *cfg.Maximo
	}
	return inteiroEntre(bruto, 0, int64(maximo))
}

func progressoManual(_ ConfigCampo, bruto []byte) (any, bool) { return inteiroEntre(bruto, 0, 100) }

func caixaValida(_ ConfigCampo, bruto []byte) (any, bool) {
	var v bool
	return v, json.Unmarshal(bruto, &v) == nil
}

type valorData struct {
	Data    *string `json:"data"`
	ComHora *bool   `json:"comHora"`
}

func dataValida(_ ConfigCampo, bruto []byte) (any, bool) {
	var d valorData
	if estrito(bruto, &d) != nil || d.Data == nil || d.ComHora == nil {
		return nil, false
	}
	_, err := time.Parse(time.RFC3339, *d.Data)
	return d, err == nil
}

type valorLocal struct {
	Endereco *string  `json:"endereco"`
	Lat      *float64 `json:"lat,omitempty"`
	Lng      *float64 `json:"lng,omitempty"`
}

func localValido(_ ConfigCampo, bruto []byte) (any, bool) {
	var l valorLocal
	if estrito(bruto, &l) != nil || l.Endereco == nil || !textoValido(*l.Endereco, 500) {
		return nil, false
	}
	return l, (l.Lat == nil || math.Abs(*l.Lat) <= 90) && (l.Lng == nil || math.Abs(*l.Lng) <= 180)
}

func emailValido(_ ConfigCampo, bruto []byte) (any, bool) {
	var s string
	if json.Unmarshal(bruto, &s) != nil || !textoValido(s, 254) {
		return nil, false
	}
	a, err := mail.ParseAddress(s)
	return s, err == nil && a.Name == "" && a.Address == s
}

func telefoneOk(_ ConfigCampo, bruto []byte) (any, bool) {
	var s string
	return s, json.Unmarshal(bruto, &s) == nil && telefoneValido.MatchString(s)
}

func urlValida(_ ConfigCampo, bruto []byte) (any, bool) {
	var s string
	if json.Unmarshal(bruto, &s) != nil || !textoValido(s, 2000) {
		return nil, false
	}
	u, err := url.Parse(s)
	return s, err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// opcaoDe confere o id contra as opções da config.
func opcaoDe(cfg ConfigCampo, id string) bool {
	for _, o := range cfg.Opcoes {
		if o.ID == id {
			return true
		}
	}
	return false
}

func opcaoValida(cfg ConfigCampo, bruto []byte) (any, bool) {
	var s string
	return s, json.Unmarshal(bruto, &s) == nil && opcaoDe(cfg, s)
}

// listaDeIDs lê até maximo ids sem repetir, no formato canônico; vazia = nil (limpar).
func listaDeIDs(bruto []byte, maximo int) ([]pgtype.UUID, bool) {
	var ss []string
	if json.Unmarshal(bruto, &ss) != nil || ss == nil || len(ss) > maximo {
		return nil, false
	}
	return idsDoCorpo(&ss, maximo)
}

func idsAte(maximo int) conferidor {
	return func(_ ConfigCampo, bruto []byte) (any, bool) {
		ids, ok := listaDeIDs(bruto, maximo)
		if !ok || len(ids) == 0 {
			return nil, ok
		}
		return ids, true
	}
}

func pessoasValidas(cfg ConfigCampo, bruto []byte) (any, bool) {
	maximo := 1
	if cfg.Varias != nil && *cfg.Varias {
		maximo = 50
	}
	return idsAte(maximo)(cfg, bruto)
}

func etiquetasValidas(cfg ConfigCampo, bruto []byte) (any, bool) {
	ids, ok := listaDeIDs(bruto, 50)
	if !ok || len(ids) == 0 {
		return nil, ok
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		if out[i] = id.String(); !opcaoDe(cfg, out[i]) {
			return nil, false
		}
	}
	return out, true
}
