package minutas

import (
	"cmp"
	"context"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Tarja é a anonimização da 019 (itens 7 e 14) para outro módulo que manda texto solto à IA (IA Jurídica, 034-C).
// Usa a tarja larga, que também cobre nomes de terceiros; a tabela de volta vive só nesta instância.
type Tarja struct{ a *anonimizador }

// NovaTarja abre uma tabela vazia; uma por pergunta, para os marcadores não vazarem entre pedidos.
func NovaTarja() *Tarja { return &Tarja{a: novoAnonimizadorSigiloso()} }

// Tarjar troca o dado pessoal por marcador.
func (t *Tarja) Tarjar(texto string) string { return t.a.tarjar(texto) }

// Devolver põe o texto real no lugar dos marcadores da resposta.
func (t *Tarja) Devolver(texto string) string { return t.a.devolver(texto) }

// NomesComPalavra devolve os nomes cadastrados do escritório que têm alguma das palavras, sem acento; quem liga é o cmd/nm.
type NomesComPalavra func(ctx context.Context, tenant pgtype.UUID, palavras []string) ([]string, error)

// TarjaDaPergunta é a NovaTarja do que a pessoa digita: esconde também o nome cadastrado que os textos trazem, em qualquer
// caixa, que a tarja larga só vê com maiúscula (spec 115, item 12b).
func TarjaDaPergunta(ctx context.Context, nomes NomesComPalavra, tenant pgtype.UUID, textos ...string) *Tarja {
	return &Tarja{a: daPergunta(ctx, nomes, tenant, true, textos...)}
}

// daPergunta é o anonimizador com os nomes cadastrados que os textos trazem; terceiros liga a tarja larga. Sem conseguir ler
// os nomes, a pergunta segue com a tarja de sempre.
func daPergunta(ctx context.Context, nomes NomesComPalavra, tenant pgtype.UUID, terceiros bool, textos ...string) *anonimizador {
	a := novoAnonimizador()
	a.pessoas = terceiros
	palavras := palavrasDeNome(textos)
	if nomes == nil || len(palavras) == 0 {
		return a
	}
	achados, err := nomes(ctx, tenant, palavras)
	if err != nil {
		slog.ErrorContext(ctx, "nomes do escritório não lidos: a pergunta segue sem eles na tarja", "tenant_id", tenant.String(), "erro", err)
		return a
	}
	a.cadastrados = pessoasDe(achados)
	return a
}

// palavrasDeNome são as palavras dos textos que podem ser do nome de alguém. O histórico é longo: o mapa evita comparar todas com todas.
func palavrasDeNome(textos []string) []string {
	vistas := map[string]bool{}
	for _, t := range textos {
		for _, p := range palavrasDe(visivel(t)) {
			if utf8.RuneCountInString(p.base) > 1 && !ligacoes[p.base] && !comum(p.base) {
				vistas[p.base] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(vistas))
}

func pessoasDe(nomes []string) [][]palavra {
	var out [][]palavra
	for _, n := range nomes {
		if ps := nomeDeGente(n); ps != nil {
			out = append(out, ps)
		}
	}
	return out
}

// nomeDeGente são as palavras do nome cadastrado que parece de pessoa, sem as de assunto ("Maria Souza BPC"); nil quando não
// parece: uma palavra só ("Justiça", "Vida"), empresa, órgão ou lugar ("Banco do Brasil", "Hospital Aristides Maltez").
func nomeDeGente(nome string) []palavra {
	todas := nomeDe(nome)
	ps := slices.DeleteFunc(slices.Clone(todas), conhecida)
	if len(ps) > 1 && ehPrimeiroNome(ps[0]) {
		return ps
	}
	ps = slices.DeleteFunc(ps, func(p palavra) bool { return soComSinal[p.base] })
	if len(ps) < 2 || conhecida(todas[0]) || santos[todas[0].base] {
		return nil
	}
	escrito := palavrasDe(visivel(nome))
	for i := range escrito {
		if sufixoDeEmpresa(escrito, i) > 0 {
			return nil
		}
	}
	return ps
}

// reLeiComNome é a lei que todo mundo chama pelo nome de alguém: a cliente de mesmo nome não a tira da pergunta.
var reLeiComNome = regexp.MustCompile(`(?i)\blei\s+(?:n[º°o.]{0,2}\s*)?(?:\d[\d./]*[\s,(-]+)?(maria da penha|carolina dieckmann|henry borel|mariana ferrer|joana maranh[ãa]o)`)

// citados acha no texto os nomes cadastrados: inteiros, ou o primeiro nome com mais um. A lei e o lugar com nome de gente ficam.
func citados(texto string, cadastrados [][]palavra) [][2]int {
	ps, tem := palavrasDe(texto), map[string]bool{}
	for _, p := range ps {
		tem[p.base] = true
	}
	leis := reLeiComNome.FindAllStringSubmatchIndex(texto, -1)
	var out [][2]int
	for _, nome := range cadastrados {
		if len(slices.DeleteFunc(slices.Clone(nome), func(p palavra) bool { return !tem[p.base] })) < 2 {
			continue // a maioria: só divide uma palavra com o texto
		}
		for _, t := range trechosDoNome(ps, nome, false) {
			onde := [2]int{ps[t[0]].ini, ps[t[1]].fim}
			if !ehLugar(ps, t) && !slices.ContainsFunc(leis, func(l []int) bool { return onde == [2]int{l[2], l[3]} }) {
				out = append(out, onde)
			}
		}
	}
	slices.SortFunc(out, func(a, b [2]int) int { return cmp.Or(a[0]-b[0], a[1]-b[1]) })
	return out
}

// ehLugar é o trecho inteiro num dos nomesPublicos: "João Pessoa" é a cidade, também para quem tem um cliente João Pessoa Filho.
func ehLugar(ps []palavra, t [2]int) bool {
	for i := t[0]; i <= t[1]; i++ {
		if !publico(ps, i) {
			return false
		}
	}
	return true
}

// trocarCadastrados tarja os nomes pela posição, e não por busca: a mesma pergunta pode citar a cliente e a lei de mesmo nome.
func (a *anonimizador) trocarCadastrados(texto string) string {
	if len(a.cadastrados) == 0 {
		return texto
	}
	texto = visivel(texto)
	var b strings.Builder
	pos, trechos := 0, citados(texto, a.cadastrados)
	for i := 0; i < len(trechos); i++ {
		ini, fim := trechos[i][0], trechos[i][1]
		for ; i+1 < len(trechos) && trechos[i+1][0] < fim; i++ { // dois cadastros no mesmo trecho: vale a união
			fim = max(fim, trechos[i+1][1])
		}
		b.WriteString(texto[pos:ini])
		b.WriteString(a.marcador("NOME", texto[ini:fim]))
		pos = fim
	}
	b.WriteString(texto[pos:])
	return b.String()
}

// TermoComDado vai para o registro no lugar do termo que a limpeza recusou ou que não deu para conferir.
const TermoComDado = "[termo com dado pessoal]"

var (
	// reSite é o site que o provedor põe na busca ("site:stj.jus.br"): não é de ninguém do escritório. O caminho dele não fica.
	reSite         = regexp.MustCompile(`(?i)\b(?:https?://)?((?:[a-z0-9-]+\.)+(?:com|br|org|net|gov|app|io))\b(?:[/?#]\S*)?`)
	reParteDoTermo = regexp.MustCompile(reMarcador.String() + `|` + reSite.String() + `|[\p{L}\p{N}]+`)
)

// TermoDoRegistro é o termo buscado como a direção o vê (spec 115, item 12b): onde a tarja ou a limpeza do tema tirou um nome
// fica "[nome]". O que a limpeza recusa vira o TermoComDado.
func TermoDoRegistro(termo string, nomes []string) string {
	a := novoAnonimizadorSigiloso()
	a.cadastrados = pessoasDe(nomes)
	marcado := a.tarjar(emUmaLinha(termo))
	leis := reLeiComNome.FindAllStringSubmatch(marcado, -1)
	nomes = slices.DeleteFunc(slices.Clone(nomes), func(n string) bool {
		ps := nomeDeGente(n)
		return ps == nil || slices.ContainsFunc(leis, func(l []string) bool { return strings.HasPrefix(semAcento(l[1]), ps[0].base+" ") })
	})
	tema := emUmaLinha(reSite.ReplaceAllString(marcado, " "))
	limpo, recusa := LimparTema(tema, "", nomes)
	switch {
	case recusa != "":
		return TermoComDado
	case utf8.RuneCountInString(tema) > MaxRunasTema:
		return limpo // só palavra pública, sem a frase do termo
	}
	return comMarcador(marcado, limpo)
}

// comMarcador refaz o termo com o marcador onde a limpeza tirou palavra. Só fica a palavra que está no limpo, na mesma ordem, e
// o que não é dado: ligação, título, rótulo, site e o marcador do documento ("[CPF_0001]").
func comMarcador(marcado, limpo string) string {
	ficam, ultimo, pos := palavrasDe(limpo), "", 0
	var b strings.Builder
	for _, l := range reParteDoTermo.FindAllStringSubmatchIndex(marcado, -1) {
		parte, sai := marcado[l[0]:l[1]], ""
		switch base := semAcento(parte); {
		case l[2] >= 0:
			parte = marcado[l[2]:l[3]]
		case parte[0] == '[':
			if strings.HasPrefix(parte, "[NOME_") || strings.HasPrefix(parte, "[PESSOA_") {
				sai = "[nome]"
			}
		case len(ficam) > 0 && ficam[0].base == base:
			ficam = ficam[1:]
		case !ligacoes[base] && !titulos[base] && !rotulos[base]:
			sai = tipoDoTirado(parte)
		}
		if sai == "" || sai != ultimo { // o nome de três palavras é um marcador só
			b.WriteString(marcado[pos:l[0]] + cmp.Or(sai, parte))
		}
		pos, ultimo = l[1], sai
	}
	return b.String() + marcado[pos:]
}

func tipoDoTirado(palavra string) string {
	if strings.ContainsFunc(palavra, unicode.IsDigit) {
		return "[número]"
	}
	return "[nome]"
}
