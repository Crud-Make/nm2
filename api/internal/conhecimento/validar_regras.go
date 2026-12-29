package conhecimento

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Regras da validação dos fragmentos (spec 091, "Correção e validação"); regex própria, independente do detector.
var idRotuladoValidacao = regexp.MustCompile("\\b(?i:id)\\b(?:\\*\\*)?\\s*:\\s*(?:\\*\\*)?\\s*`?([0-9a-z]{7,12})\\b")

// marcadorValidacao é o início de cada tarefa no export do ClickUp, copiado de controladoria/clickup_ler.go:21.
var marcadorValidacao = regexp.MustCompile(`<!--\s*registro-clickup:([A-Za-z0-9_-]+)\s*-->`)

// Tipos de problema e o aviso da validação.
const (
	ProblemaCabecalho       = "cabecalho"
	ProblemaTextoAusente    = "texto_ausente"
	ProblemaIDDeOutra       = "id_de_outra_tarefa"
	ProblemaSemFragmento    = "tarefa_sem_fragmento"
	ProblemaOriginal        = "original_indisponivel"
	ProblemaTituloDiferente = "titulo_diferente"
	ProblemaDuplicado       = "duplicado"
	AvisoRefragmentar       = "aguardando_refragmentar"
	ultimaLinhaMaxima       = 120
	maxExemplosDeFragmentos = 50
	linhaOmitida            = "[linha omitida: credencial]"
)

// trechoGravado é um trecho ativo como está no banco.
type trechoGravado struct {
	posicao  int
	conteudo string
	tarefa   string // "" quando tarefa_id é nulo
}

// idsRotulados devolve os IDs do ClickUp rotulados ("ID:", "**ID:**", "id: `x`") do texto, sem repetição.
func idsRotulados(texto string) []string {
	var ids []string
	for _, m := range idRotuladoValidacao.FindAllStringSubmatch(texto, -1) {
		g := m[1]
		if strings.ContainsAny(g, "0123456789") && strings.ContainsAny(g, "abcdefghijklmnopqrstuvwxyz") && !slices.Contains(ids, g) {
			ids = append(ids, g)
		}
	}
	return ids
}

// idsDosMarcadores devolve os IDs dos marcadores "<!-- registro-clickup:<id> -->" do texto, sem repetição.
func idsDosMarcadores(texto string) []string {
	var ids []string
	for _, m := range marcadorValidacao.FindAllStringSubmatch(texto, -1) {
		if !slices.Contains(ids, m[1]) {
			ids = append(ids, m[1])
		}
	}
	return ids
}

// tarefasDoOriginal é o gabarito das tarefas da fonte: os marcadores do export quando houver, senão os IDs rotulados.
func tarefasDoOriginal(original string) []string {
	if ids := idsDosMarcadores(original); ids != nil {
		return ids
	}
	return idsRotulados(original)
}

// semEspacos tira todo espaço: a divisão junta parágrafos e quebra linhas longas, o texto em si não muda.
func semEspacos(t string) string { return strings.Join(strings.Fields(t), "") }

// corpoDoTrecho é o trecho sem o cabeçalho: a linha "[Tarefa x] título" e a "Lista: <nome>" logo abaixo, que o corte
// pelo marcador repete em toda parte (no original ela é o "# Lista:" do começo, fora do texto da tarefa).
func corpoDoTrecho(t trechoGravado) string {
	if tarefaDoTrecho(t.conteudo) == "" {
		return t.conteudo
	}
	_, corpo, _ := strings.Cut(t.conteudo, "\n")
	if strings.HasPrefix(corpo, "Lista: ") {
		_, corpo, _ = strings.Cut(corpo, "\n")
	}
	return corpo
}

// textoNoOriginal confere o corpo no original; sem achar, tenta sem os 200 caracteres da sobreposição.
func textoNoOriginal(corpo, original string) bool {
	c := semEspacos(corpo)
	if c == "" || strings.Contains(original, c) {
		return true
	}
	if r := []rune(corpo); len(r) > sobreposicao {
		return strings.Contains(original, semEspacos(string(r[sobreposicao:])))
	}
	return false
}

// linhasNoOriginal confere linha a linha: o trecho de tabela repete o título e o cabeçalho, longe da linha dele.
func linhasNoOriginal(corpo, original string) bool {
	for l := range strings.Lines(corpo) {
		if !strings.Contains(original, semEspacos(l)) {
			return false
		}
	}
	return true
}

// problemasDoTrecho aplica as regras a, b e c a um trecho; estranhos são os IDs de outra tarefa rotulados ou de
// marcador do export (o marcador da tarefa seguinte dentro do trecho é a mistura de tarefas).
func problemasDoTrecho(t trechoGravado, original string, conferirTexto bool) (tipos, estranhos []string) {
	if tarefaDoTrecho(t.conteudo) != t.tarefa {
		tipos = append(tipos, ProblemaCabecalho)
	}
	corpo := corpoDoTrecho(t)
	if conferirTexto && !textoNoOriginal(corpo, original) && (t.tarefa != "" || !linhasNoOriginal(corpo, original)) {
		tipos = append(tipos, ProblemaTextoAusente)
	}
	for _, id := range append(idsRotulados(corpo), idsDosMarcadores(corpo)...) {
		if id != t.tarefa && !slices.Contains(estranhos, id) {
			estranhos = append(estranhos, id)
		}
	}
	if len(estranhos) > 0 {
		tipos = append(tipos, ProblemaIDDeOutra)
	}
	return tipos, estranhos
}

// problemasDoFragmento monta os problemas do trecho com parte, tarefa e última linha; a fonte fica com quem chama.
func problemasDoFragmento(t trechoGravado, original string, conferirTexto bool) []ProblemaFragmento {
	tipos, estranhos := problemasDoTrecho(t, original, conferirTexto)
	ps := make([]ProblemaFragmento, 0, len(tipos))
	for _, tipo := range tipos {
		p := ProblemaFragmento{Parte: t.posicao + 1, Tarefa: t.tarefa, Tipo: tipo, UltimaLinha: ultimaLinha(t.conteudo)}
		if tipo == ProblemaIDDeOutra {
			p.IDsEstranhos = estranhos
		}
		ps = append(ps, p)
	}
	return ps
}

// ultimaLinha é a última linha não vazia do trecho, mascarada e com até 120 caracteres.
func ultimaLinha(t string) string {
	linhas := strings.Split(strings.TrimSpace(t), "\n")
	return LinhaSegura(linhas[len(linhas)-1], ultimaLinhaMaxima)
}

// primeiraLinha é a primeira linha não vazia do texto, mascarada e com até 120 caracteres.
func primeiraLinha(t string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(t), "\n")
	return LinhaSegura(l, ultimaLinhaMaxima)
}

// LinhaSegura mascara a credencial da linha, omite a linha que ainda acusar credencial e corta em maximo caracteres.
func LinhaSegura(l string, maximo int) string {
	l = mascararCredenciais(strings.TrimSpace(l))
	if TemCredencial(l) {
		return linhaOmitida
	}
	if utf8.RuneCountInString(l) > maximo {
		l = string([]rune(l)[:maximo])
	}
	return l
}

// TituloDoCabecalho é o título depois de "[Tarefa <id>]" na primeira linha do trecho, mascarado ("" sem cabeçalho);
// a segunda linha do cabeçalho, quando houver, não entra.
func TituloDoCabecalho(conteudo string) string {
	loc := cabecalhoTarefa.FindStringIndex(conteudo)
	if loc == nil {
		return ""
	}
	linha, _, _ := strings.Cut(conteudo[loc[1]:], "\n")
	return LinhaSegura(linha, tituloMaximo)
}
