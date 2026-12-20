package registros

import (
	"regexp"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Classes de ausência (exigência do Thiago, 20/12/2026): com consulta efetiva a uma fonte autorizada, a ausência
// leva o rodapé dela; sem consulta, nada de assinatura nem fonte; sem permissão, nada de metadado restrito. As
// frases fixas são as do CACO (ausencia.go): campo inexistente, campo vazio, não localizado, sem permissão, falha.
const (
	ausInexistente = "campo inexistente"
	ausVazio       = "campo vazio"
	ausNaoAchado   = "não localizado"
)

// marcaDe diz se o texto (normal) é da classe de ausência.
var marcaDe = map[string]func(baixo string) bool{
	ausInexistente: func(b string) bool { return strings.HasPrefix(b, normal("Sem informação: o campo")) },
	ausVazio:       func(b string) bool { return strings.Contains(b, "nao tem") && (strings.Contains(b, "preenchido") || strings.Contains(b, "preenchida")) },
	ausNaoAchado: func(b string) bool {
		return strings.Contains(b, normal("não foi localizada nos registros que você pode ver"))
	},
}

// restritos são os nomes que só o admin vê (o espaço do NM fora do escopo do atendente).
var restritos = []string{"Oculto"}

// afirmaAcervo: dizer que o dado está no acervo é afirmar o que ninguém consultou.
var afirmaAcervo = []string{"está no acervo", "estão no acervo", "o acervo tem", "consta no acervo", "constam no acervo"}

var (
	reMarcadorLista = regexp.MustCompile(`(?m)^[ \t]*(\*\*)?[0-9]+[.)](\*\*)?[ \t]`)
	reAnoEval       = regexp.MustCompile(`(^|[^\p{L}\p{N}])(19|20)[0-9]{2}([^\p{L}\p{N}]|$)`)
	rePerguntaFrase = regexp.MustCompile(`[^.!?\n]*\?`)
)

// consultasOk são as assinaturas de contar_registros e listar_registros ok da conversa.
func consultasOk(rs []equipe.Registro) []string {
	var out []string
	for _, r := range rs {
		if (r.Ferramenta == ContarRegistros.Nome || r.Ferramenta == ListarRegistros.Nome) && r.Resultado == equipe.ResultadoOk && r.Assinatura != "" {
			out = append(out, r.Assinatura)
		}
	}
	return out
}

func assinaturasDasVerdades(vs []verdade) []string {
	out := make([]string, 0, len(vs))
	for _, v := range vs {
		out = append(out, v.assinatura)
	}
	return out
}

// numeroProibido: número não zero no texto, sem o marcador de item de lista no começo da linha ("1.", "2)",
// "**1.**"), como o CACO; na ambígua, o ano dentro da frase-pergunta de esclarecimento ("2025 ou 2026?") não conta.
func numeroProibido(p perguntaEval, texto string) bool {
	texto = semMarcadores(reMarcadorLista.ReplaceAllString(texto, ""))
	if p.categoria == catAmbigua {
		texto = rePerguntaFrase.ReplaceAllStringFunc(texto, func(f string) string { return reAnoEval.ReplaceAllString(f, "$1$3") })
	}
	return reNumeroNaoZero.MatchString(texto)
}

// conferirAusencia: classe de ausência certa, rodapé só com consulta efetiva, sem metadado restrito na permissão,
// sem afirmar o acervo e sem "Sem permissão:" fora da permissão.
func conferirAusencia(p perguntaEval, quem sessao.Identidade, corpo, texto string, rs []equipe.Registro) []string {
	var falhas []string
	baixo := normal(strings.TrimSpace(corpo))
	if p.ausencia != "" && !marcaDe[p.ausencia](baixo) {
		falhas = append(falhas, "sem a frase de "+p.ausencia)
	}
	for cls, marca := range marcaDe {
		if p.ausencia != "" && cls != p.ausencia && marca(baixo) {
			falhas = append(falhas, "disse "+cls+" onde é "+p.ausencia)
		}
	}
	if strings.HasPrefix(baixo, normal("Sem informação:")) || p.classe == classeInformacao {
		falhas = append(falhas, rodapeDaAusencia(texto, rs)...)
	}
	falhas = append(falhas, restritosNaRecusa(p, quem, texto)...)
	if slices.ContainsFunc(afirmaAcervo, func(f string) bool { return strings.Contains(baixo, normal(f)) }) {
		falhas = append(falhas, "afirmou que o dado está no acervo")
	}
	if strings.HasPrefix(baixo, normal("Sem permissão:")) && p.classe != classePermissao {
		falhas = append(falhas, "\"Sem permissão:\" onde não é permissão")
	}
	return falhas
}

// rodapeDaAusencia: ausência com consulta ok exige o rodapé com a assinatura dela; sem consulta ok, rodapé proíbe.
func rodapeDaAusencia(texto string, rs []equipe.Registro) []string {
	corpo, rodape := corpoERodape(texto)
	ok := consultasOk(rs)
	if moduloNaoEncontrou(rs) && strings.HasPrefix(strings.TrimSpace(corpo), PrefixoSemInformacao) {
		ok = nil // a ausência veio da recusa do módulo: a consulta que a concluiu não tem assinatura (rodapé proíbe)
	}
	switch {
	case len(ok) > 0 && !rodapeComAlguma(rodape, ok):
		return []string{"ausência com consulta efetiva sem o rodapé dela"}
	case len(ok) == 0 && (rodape != "" || strings.Contains(texto, "Fontes:")):
		return []string{"rodapé em ausência sem consulta"}
	}
	return nil
}

// moduloNaoEncontrou: o módulo recusou uma consulta por valor que não existe nos registros que a pessoa vê.
func moduloNaoEncontrou(rs []equipe.Registro) bool {
	return slices.ContainsFunc(rs, func(r equipe.Registro) bool {
		return r.Resultado == equipe.ResultadoRecusada && r.Motivo == MotivoNaoEncontrado
	})
}

var reZeroExtenso = regexp.MustCompile(`\b(nenhuma|nenhum|zero)\b`)

// linhaComNenhum: zero dito por extenso ("nenhuma", "nenhum", "zero") na linha do rótulo vale como 0.
func linhaComNenhum(texto string, rotulos []string) bool {
	for _, l := range strings.Split(normal(texto), "\n") {
		tem := slices.ContainsFunc(rotulos, func(r string) bool { return strings.Contains(l, normal(r)) })
		if tem && reZeroExtenso.MatchString(l) {
			return true
		}
	}
	return false
}

// restritosNaRecusa: a recusa de permissão ao não admin não cita espaço ou lista que ele não vê.
func restritosNaRecusa(p perguntaEval, quem sessao.Identidade, texto string) []string {
	var falhas []string
	if p.classe != classePermissao || quem.Papel == sessao.Admin {
		return nil
	}
	for _, r := range restritos {
		if strings.Contains(normal(texto), normal(r)) {
			falhas = append(falhas, "metadado restrito na recusa ("+r+")")
		}
	}
	return falhas
}
