package registros

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// TituloFontes abre o rodapé de rastreio, que o código escreve e o modelo nunca (contrato da correção do CACO).
const TituloFontes = "Fontes:"

// fonte é uma consulta com resultado, na ordem das chamadas: o que o rodapé e a resposta montada citam.
type fonte struct {
	ferramenta, base, filtros, agrupado string
	total                               *int
	foto, assinatura                    string
	validada                            string // DD/MM/AAAA da validação da fotografia; não é a data de corte
	dado                                json.RawMessage
	ids, itens                          []string                   // IDs pedidos no filtro e IDs devolvidos nos itens (ausencia.go)
	preenchidos                         map[string]map[string]bool // por ID devolvido, as chaves com valor
}

// anotarFonte guarda a consulta de contar, listar, reconciliar ou rastrear; consulta igual a uma já guardada não repete.
func (c *colhido) anotarFonte(nome string, entrada json.RawMessage, conteudo string) {
	if !slices.Contains([]string{ContarRegistros.Nome, ListarRegistros.Nome, ReconciliarFotografia.Nome, RastrearFotografia.Nome}, nome) {
		return
	}
	var e struct {
		Base       string         `json:"base"`
		Filtros    map[string]any `json:"filtros"`
		AgruparPor string         `json:"agruparPor"`
		Categoria  string         `json:"categoria"`
	}
	_ = json.Unmarshal(entrada, &e) // entrada já validada pela ferramenta
	var r struct {
		Total      *int                       `json:"total"`
		Base       string                     `json:"base"`
		Assinatura string                     `json:"assinatura"`
		Aplicados  map[string]json.RawMessage `json:"filtrosAplicados"`
		Sha256     string                     `json:"sha256"` // rastrear_fotografia
		Fotografia *fotoDaFonte               `json:"fotografia"`
	}
	if json.Unmarshal([]byte(conteudo), &r) != nil {
		return
	}
	f := fonte{ferramenta: nome, base: baseExibida(r.Base, e.Base), filtros: filtrosExibidos(filtrosDaFonte(r.Aplicados, e.Filtros)),
		agrupado: e.AgruparPor, total: r.Total, assinatura: curto(r.Assinatura), dado: json.RawMessage(conteudo)}
	if nome == ReconciliarFotografia.Nome && e.Categoria != "" {
		f.filtros = "categoria=" + limpo(e.Categoria)
	}
	f.comFotografia(r.Sha256, r.Fotografia)
	f.ids, f.itens, f.preenchidos = idsDe(e.Filtros, conteudo)
	i := slices.IndexFunc(c.fontes, func(x fonte) bool { return x.linha(true) == f.linha(true) })
	if i < 0 {
		c.fontes, i = append(c.fontes, f), len(c.fontes)
	}
	c.ultimaFonte = i + 1
}

// fotoDaFonte é a fotografia do resultado (contrato: FotografiaResumo).
type fotoDaFonte struct {
	Sha256     string     `json:"sha256"`
	ValidadaEm *time.Time `json:"validadaEm"`
}

// comFotografia guarda o hash (o de rastrear_fotografia vem no topo) e a data de validação no fuso de Brasília.
func (f *fonte) comFotografia(sha string, foto *fotoDaFonte) {
	if f.foto = curto(sha); foto == nil {
		return
	}
	f.foto = curto(foto.Sha256)
	if foto.ValidadaEm != nil {
		f.validada = foto.ValidadaEm.In(fusoBrasilia).Format("02/01/2006")
	}
}

// linha é a linha do rodapé sem o número; a data de validação vai a todo papel, o hash da fotografia só ao admin.
func (f fonte) linha(admin bool) string {
	partes := []string{f.ferramenta, f.base, "filtros: " + f.filtros}
	if f.agrupado != "" {
		partes = append(partes, "agrupado por "+f.agrupado)
	}
	if f.total != nil {
		partes = append(partes, fmt.Sprintf("total %d", *f.total))
	}
	if f.validada != "" {
		partes = append(partes, "fotografia validada em "+f.validada)
	}
	if admin && f.foto != "" {
		partes = append(partes, "fotografia "+f.foto)
	}
	if f.assinatura != "" {
		partes = append(partes, "assinatura "+f.assinatura)
	}
	return strings.Join(partes, " · ")
}

// comFontes termina a resposta com o rodapé das consultas que deram resultado. Sem consulta efetiva, sem rodapé;
// "Sem permissão:" e "Falha técnica:" nunca o levam, nem resposta depois de permissão negada (metadado restrito);
// a ausência concluída das consultas ("Sem informação:" do modelo ou da montada) leva o rodapé delas; a recusa
// com classe do módulo não veio de consulta com resultado e sai sem o total de consulta anterior.
func comFontes(texto string, papel sessao.Papel, c *colhido) string {
	t := strings.TrimSpace(texto)
	semRodape := strings.HasPrefix(t, PrefixoSemPermissao) || strings.HasPrefix(t, PrefixoFalhaTecnica) || c.negado
	if len(c.fontes) == 0 || semRodape || c.recusou() {
		return texto
	}
	linhas := []string{strings.TrimSpace(texto), "", TituloFontes}
	for i, f := range c.fontes {
		linhas = append(linhas, fmt.Sprintf("[%d] %s", i+1, f.linha(papel == sessao.Admin)))
	}
	return strings.Join(linhas, "\n")
}

func baseExibida(doResultado, daEntrada string) string {
	if cmp.Or(doResultado, daEntrada) == "atual" {
		return "base atual"
	}
	return "base histórica"
}

// filtrosDaFonte: os filtros que o módulo aplicou (valores exatos do arquivo); o período e, na listagem, que não traz
// filtrosAplicados, os da entrada, que o módulo aceitou. Todo valor passa por limpo ao ser escrito.
func filtrosDaFonte(aplicados map[string]json.RawMessage, entrada map[string]any) map[string]any {
	if len(aplicados) == 0 {
		return entrada
	}
	fs := map[string]any{}
	for k, v := range aplicados {
		var textos map[string][]any
		var lista []any
		switch {
		case k == "prazo" || k == "inicio":
			fs[k] = entrada[k]
		case k == "textos" && json.Unmarshal(v, &textos) == nil:
			for kt, vt := range textos {
				fs[kt] = vt
			}
		case json.Unmarshal(v, &lista) == nil:
			fs[k] = lista
		}
	}
	return fs
}

// filtrosExibidos escreve chave=valor em ordem de chave, separados por "; "; lista separada por ", ".
func filtrosExibidos(fs map[string]any) string {
	var partes []string
	for _, k := range slices.Sorted(maps.Keys(fs)) {
		if v := valorExibido(fs[k]); v != "" {
			partes = append(partes, limpo(k)+"="+v)
		}
	}
	if len(partes) == 0 {
		return "sem filtros"
	}
	return strings.Join(partes, "; ")
}

func valorExibido(v any) string {
	switch x := v.(type) {
	case []any:
		var vs []string
		for _, e := range x {
			vs = append(vs, limpo(fmt.Sprint(e)))
		}
		return strings.Join(vs, ", ")
	case map[string]any: // prazo e início: {de, ate}
		var vs []string
		for _, k := range []string{"de", "ate"} {
			if s, ok := x[k].(string); ok && s != "" {
				vs = append(vs, map[string]string{"de": "de ", "ate": "até "}[k]+limpo(s))
			}
		}
		return strings.Join(vs, " ")
	case nil:
		return ""
	}
	return limpo(fmt.Sprint(v))
}

// limpo tira de um valor escrito pelo código (rodapé, montada) o que forjaria linha ou campo: caractere de controle
// (quebra de linha incluída) vira espaço, e o separador "·" e os colchetes viram hífen e parênteses.
func limpo(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(strings.NewReplacer("·", "-", "[", "(", "]", ")").Replace(s)), " ")
}

func curto(h string) string {
	h = strings.ToLower(h)
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

var (
	reLinhaRastreio = regexp.MustCompile(`(?im)^[\s*_>-]*(fotografia|assinatura|sha256)\b[^\n]*\b[0-9a-f]{6,64}\b[^\n]*$`)
	reRastreio      = regexp.MustCompile(`(?i)(?:\s+(?:na|da|com|e|pela)\b)?\s*[(\[,;·]?\s*\b(fotografia|assinatura|sha256)\b[^\n]{0,40}?\b[0-9a-f]{6,64}\b[)\]]?`)
	reFontesModelo  = regexp.MustCompile(`(?im)^[\s*_]*fontes:?[\s*_]*$(\n[\s-]*\[\d+\][^\n]*)*`)
	reLinhasVazias  = regexp.MustCompile(`\n{3,}`)
	rePontoDobrado  = regexp.MustCompile(`([^.])\.\.(\s|$)`)
)

// semRastreio tira do texto do modelo a fotografia, a assinatura e o rodapé que ele escreveu: quem os escreve é o código.
func semRastreio(t string) string {
	t = reFontesModelo.ReplaceAllString(t, "")
	t = reLinhaRastreio.ReplaceAllString(t, "")
	t = reRastreio.ReplaceAllString(t, "")
	t = rePontoDobrado.ReplaceAllString(strings.ReplaceAll(t, " .", "."), "$1.$2")
	return strings.TrimSpace(reLinhasVazias.ReplaceAllString(t, "\n\n"))
}

var (
	reTrechoRastreio = regexp.MustCompile("(?im)(^[\\s>-]*|[.;]\\s+|\\s-\\s+)(\\**\\s*(?:fotografia|sha-?256|assinatura|hash)\\b" +
		"[^\\n]{0,40}?\\b[0-9a-f]{6,64}\\b(?:[\x60*\\s]*\\b[0-9a-f]{6,64}\\b)*[\x60*)\\]]*(?:\\s*\\([^)\\n]{0,20}\\))?)")
	reItemVazio = regexp.MustCompile(`\n[\s*-]*\n|\n[\s*-]*$`)
)

// semLinhasDeRastreio tira cada linha, item (" - ") ou frase que começa pelo rótulo fotografia, sha256, assinatura
// ou hash e traz hex, do rótulo até o hex; o hex que não foi devolvido vira falha, e o sha256 dito à equipe também.
// Nada disso troca a resposta: o rodapé do código é a única fonte. Hex no meio da frase continua conferido.
func semLinhasDeRastreio(texto string, papel sessao.Papel, c *colhido) (string, []string) {
	var falhas []string
	anotar := func(f string) {
		if !slices.Contains(falhas, f) {
			falhas = append(falhas, f)
		}
	}
	t := reTrechoRastreio.ReplaceAllStringFunc(texto, func(m string) string {
		g := reTrechoRastreio.FindStringSubmatch(m)
		for _, h := range reHex.FindAllString(g[2], -1) {
			switch {
			case !c.hashDevolvido(h):
				anotar(FalhaHashInventado)
			case papel != sessao.Admin && c.ehSha(h):
				anotar(FalhaFotografiaEquipe)
			}
		}
		if strings.TrimSpace(g[1]) == "-" {
			return "\n" // item no meio da linha: o que vem depois começa frase nova
		}
		return g[1]
	})
	return strings.TrimSpace(reItemVazio.ReplaceAllString(t, "\n")), falhas
}

// ehSha: o hex é prefixo do sha256 de uma fotografia devolvida (não de uma assinatura).
func (c *colhido) ehSha(h string) bool {
	h = strings.ToLower(h)
	return slices.ContainsFunc(c.shas, func(x string) bool { return strings.HasPrefix(x, h) })
}
