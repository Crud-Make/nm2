package registros

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// fusoBrasilia é fixo em -03:00 (sem horário de verão desde 2019), o mesmo dia que o módulo historico usa.
var fusoBrasilia = time.FixedZone("BRT", -3*60*60)

var reMesChave = regexp.MustCompile(`^\d{4}-\d{2}$`)

// chavesDeRotulo são as chaves do contrato cujo valor é espaço, pasta, lista, status ou prioridade.
var chavesDeRotulo = []string{"espaco", "pasta", "lista", "statusHistorico", "prioridadeHistorica", "status", "prioridade"}

// colhido é o que as ferramentas devolveram neste pedido: a única fonte de número, data e nome da resposta final.
type colhido struct {
	chamou  bool
	agora   time.Time    // o momento da pergunta, para conferir "amanhã", "hoje", "semana que vem"
	numeros map[int]bool // todo inteiro do JSON (linha, ano, tamanho): vale fora de frase de contagem
	// totais são o total de cada consulta e o tamanho da página; contagens somam a eles os totais de grupo, de valor
	// e do resumo da reconciliação. Número dentro de texto (título, campo) não entra em nenhum dos dois.
	totais       map[int]bool
	contagens    map[int]bool
	rotulos      []string        // normalizados: espaço, pasta, lista, status, prioridade e rótulo de grupo que não é pessoa
	responsaveis []string        // normalizados: responsáveis dos itens, rótulos agrupados por responsável, valores
	prazos       map[string]bool // aaaa-mm-dd de prazoEm, no fuso de Brasília
	// horarios são "aaaa-mm-dd hh:mm" de prazoEm e inicioEm no horário local (America/Sao_Paulo, -03:00), para
	// conferir a hora citada junto da data ("10/03/2026 04:00").
	horarios map[string]bool
	datas    map[string]bool   // aaaa-mm-dd no fuso de Brasília
	meses    map[string]bool   // aaaa-mm
	hashes   []string          // assinaturas e sha256 de fotografia, em minúsculas
	shas     []string          // só os sha256 de fotografia, para ver o vazamento à equipe
	textos   []string          // textos devolvidos (ID, título, espaço, lista, status, rótulo, responsável), normalizados
	fontes   []fonte           // consultas com resultado, em ordem e sem repetir (rastreio.go)
	recusas  []string          // frases das recusas com classe, na ordem (montar.go)
	negado   bool              // houve recusa de permissão: o que vier depois no turno não entra
	escopos  []recusaComEscopo // as recusas com a ferramenta, a base e a classe (recusa_escopo.go)
	// soNomes: o resultado em leitura é de valores_dos_filtros, que resolve nome e não prova contagem (caso #29).
	soNomes bool
	// valores: as leituras de valores_dos_filtros, base de existência e ausência de um valor (valores_lidos.go).
	valores []valoresLidos
	// ultimaFonte é o [n] do último resultado guardado (0: não virou fonte); vai ao modelo na linha "Fonte [n].".
	ultimaFonte int
	valoresDim  []string // valores de dimensão devolvidos, sem rótulo de mês e de situação (conferir_ausencia_fechada.go)
	pergunta    string   // a pergunta normalizada (conferir.go), para o "dela/dele" do recorte (conferir_recorte.go)
	// qtdResponsaveis é o tamanho da lista de responsáveis de cada item devolvido, pelo ID normalizado.
	qtdResponsaveis map[string]int
}

func novoColhido() *colhido {
	return &colhido{agora: time.Now(), numeros: map[int]bool{}, datas: map[string]bool{}, meses: map[string]bool{},
		totais: map[int]bool{}, contagens: map[int]bool{}, prazos: map[string]bool{}, horarios: map[string]bool{},
		qtdResponsaveis: map[string]int{}}
}

// guardar anota o resultado de uma ferramenta; recusa (erro) entra como texto, para os candidatos de um nome ambíguo,
// e com a classe dela. Depois de uma recusa de permissão, o que a ferramenta devolver no turno é descartado.
func (c *colhido) guardar(nome string, entrada json.RawMessage, r ia.Resultado) {
	c.chamou, c.ultimaFonte = true, 0
	if r.Erro {
		c.texto(r.Conteudo)
		c.anotarRecusa(nome, entrada, r.Conteudo)
		return
	}
	var v any
	if c.negado || json.Unmarshal([]byte(r.Conteudo), &v) != nil {
		return
	}
	if c.soNomes = nome == ValoresDosFiltros.Nome; c.soNomes {
		c.anotarValores(entrada, r.Conteudo)
	}
	c.andar("", v)
	c.papeis(entrada, []byte(r.Conteudo))
	c.anotarFonte(nome, entrada, r.Conteudo)
	c.soNomes = false
}

// anotarRecusa guarda a frase de classe (primeira linha da recusa) com a ferramenta e a base; a reconciliação negada
// pelo papel também é permissão, mesmo com a frase antiga. A base atual restrita é sempre da base atual.
func (c *colhido) anotarRecusa(nome string, entrada json.RawMessage, conteudo string) {
	frase, _, _ := strings.Cut(conteudo, "\n")
	if nome == ReconciliarFotografia.Nome && strings.Contains(frase, "só da direção") {
		frase = FraseSemPermissaoReconciliacao
	}
	r := recusaComEscopo{ferramenta: nome, base: baseDaEntrada(entrada), classe: classeDa(frase), frase: frase}
	switch {
	case r.classe == "":
		return
	case frase == FraseSemPermissaoBaseAtual:
		r.base = "atual"
	}
	if r.classe == recusaPermissao {
		c.negado = true
	}
	if !slices.Contains(c.escopos, r) {
		c.escopos = append(c.escopos, r)
	}
	if !slices.Contains(c.recusas, frase) {
		c.recusas = append(c.recusas, frase)
	}
}

func (c *colhido) andar(chave string, v any) {
	switch x := v.(type) {
	case float64:
		if x == float64(int(x)) && !c.soNomes {
			c.numeros[int(x)] = true
			if chave == "total" {
				c.contagens[int(x)] = true
			}
		}
	case string:
		if chave == "responsaveis" {
			c.responsaveis = append(c.responsaveis, normalizar(x))
		}
		c.valor(chave, x)
	case []any:
		if !c.soNomes {
			c.numeros[len(x)] = true
		}
		for _, e := range x {
			c.andar(chave, e)
		}
	case map[string]any:
		if id, ok := x["idExterno"].(string); ok {
			if r, ok := x["responsaveis"].([]any); ok {
				c.qtdResponsaveis[normalizar(id)] = len(r)
			}
		}
		for k, e := range x {
			c.andar(k, e)
		}
	}
}

func (c *colhido) valor(chave, s string) {
	if chave == "sha256" {
		c.shas = append(c.shas, strings.ToLower(s))
	}
	if chave == "assinatura" || chave == "sha256" {
		c.hashes = append(c.hashes, strings.ToLower(s))
		return
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		local := t.In(fusoBrasilia)
		c.dia(local)
		if chave == "prazoEm" {
			c.prazos[local.Format("2006-01-02")] = true
		}
		if chave == "prazoEm" || chave == "inicioEm" {
			c.horarios[local.Format("2006-01-02 15:04")] = true
		}
		return
	}
	if (chave == "prazoTexto" || chave == "inicioTexto") && reDiaBR.MatchString(s) {
		return // o texto cru do ClickUp é mês/dia: copiado, não pode passar como texto devolvido (45#38)
	}
	if slices.Contains(chavesDeRotulo, chave) {
		c.rotulos, c.valoresDim = append(c.rotulos, normalizar(s)), append(c.valoresDim, normalizar(s))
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

// papeis lê pelas chaves do contrato o que pode provar contagem e responsável: o total do topo e o tamanho da página
// (totais), os totais de grupo, de valor e do resumo (contagens), e os nomes agrupados por responsável.
func (c *colhido) papeis(entrada, conteudo []byte) {
	var e struct {
		AgruparPor string `json:"agruparPor"`
	}
	_ = json.Unmarshal(entrada, &e) // entrada já validada; sem agrupamento, os rótulos não são responsáveis
	var r struct {
		Total  *int           `json:"total"`
		Itens  *[]any         `json:"itens"`
		Resumo map[string]int `json:"resumo"`
		Grupos []struct {
			Rotulo string `json:"rotulo"`
		} `json:"grupos"`
		Dimensoes map[string][]struct {
			Valor *string `json:"valor"`
		} `json:"dimensoes"`
	}
	if json.Unmarshal(conteudo, &r) != nil {
		return
	}
	if r.Total != nil {
		c.totais[*r.Total], c.contagens[*r.Total] = true, true
	}
	if r.Itens != nil {
		c.totais[len(*r.Itens)], c.contagens[len(*r.Itens)] = true, true
	}
	for _, n := range r.Resumo {
		c.contagens[n] = true
	}
	for _, g := range r.Grupos {
		c.grupo(e.AgruparPor, g.Rotulo)
	}
	for dim, vs := range r.Dimensoes {
		for _, v := range vs {
			c.dimensao(dim, v.Valor)
		}
	}
}

// dimensao guarda um valor de filtro devolvido: o de responsáveis é pessoa, o resto é rótulo.
func (c *colhido) dimensao(dim string, v *string) {
	switch {
	case v == nil:
	case dim == "responsaveis":
		c.responsaveis = append(c.responsaveis, normalizar(*v))
	default:
		c.rotulos, c.valoresDim = append(c.rotulos, normalizar(*v)), append(c.valoresDim, normalizar(*v))
	}
}
