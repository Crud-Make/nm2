package registros

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// fusoBrasilia é fixo em -03:00 (sem horário de verão desde 2019), o mesmo dia que o módulo historico usa.
var fusoBrasilia = time.FixedZone("BRT", -3*60*60)

var reMesChave = regexp.MustCompile(`^\d{4}-\d{2}$`)

// colhido é o que as ferramentas devolveram neste pedido: a única fonte de número, data e nome da resposta final.
type colhido struct {
	chamou  bool
	numeros map[int]bool
	datas   map[string]bool // aaaa-mm-dd no fuso de Brasília
	meses   map[string]bool // aaaa-mm
	hashes  []string        // assinaturas e sha256 de fotografia, em minúsculas
	textos  []string        // textos devolvidos (ID, título, espaço, lista, status, rótulo, responsável), normalizados
	dados   []json.RawMessage
}

func novoColhido() *colhido {
	return &colhido{numeros: map[int]bool{}, datas: map[string]bool{}, meses: map[string]bool{}}
}

// guardar anota o resultado de uma ferramenta; recusa (erro) só entra como texto, para os candidatos de um nome ambíguo.
func (c *colhido) guardar(nome string, r ia.Resultado) {
	c.chamou = true
	if r.Erro {
		c.texto(r.Conteudo)
		return
	}
	var v any
	if json.Unmarshal([]byte(r.Conteudo), &v) != nil {
		return
	}
	c.andar("", v)
	if nome == ContarRegistros.Nome || nome == ListarRegistros.Nome {
		c.dados = append(c.dados, json.RawMessage(r.Conteudo))
	}
}

func (c *colhido) andar(chave string, v any) {
	switch x := v.(type) {
	case float64:
		if x == float64(int(x)) {
			c.numeros[int(x)] = true
		}
	case string:
		c.valor(chave, x)
	case []any:
		c.numeros[len(x)] = true
		for _, e := range x {
			c.andar(chave, e)
		}
	case map[string]any:
		for k, e := range x {
			c.andar(k, e)
		}
	}
}

func (c *colhido) valor(chave, s string) {
	if chave == "assinatura" || chave == "sha256" {
		c.hashes = append(c.hashes, strings.ToLower(s))
		return
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		c.dia(t.In(fusoBrasilia))
		return
	}
	if chave == "chave" && reMesChave.MatchString(s) {
		c.meses[s] = true
	}
	c.texto(s)
}

func (c *colhido) dia(t time.Time) {
	c.datas[t.Format("2006-01-02")] = true
	c.meses[t.Format("2006-01")] = true
	c.numeros[t.Year()] = true
}

func (c *colhido) texto(s string) {
	if n := normalizar(s); len([]rune(n)) >= 4 && strings.IndexFunc(n, unicode.IsLetter) >= 0 {
		c.textos = append(c.textos, n)
	}
}

var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o",
	"ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")

// normalizar põe em minúsculas, sem acento e com um espaço só entre palavras.
func normalizar(s string) string {
	return strings.Join(strings.Fields(semAcento.Replace(strings.ToLower(s))), " ")
}
