package registros

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// verdade é o que o módulo devolve para a consulta da pergunta: a régua da resposta.
type verdade struct {
	total      int
	grupos     []historico.Grupo
	dim        string
	base       string
	assinatura string
	fotoID     string
	fotoSha    string
}

func (a *ambiente) verdadeDe(t *testing.T, quem sessao.Identidade, c historico.Consulta, listar bool) verdade {
	t.Helper()
	if !listar {
		n := a.contar(t, quem, c)
		v := verdade{total: n.Total, grupos: n.Grupos, dim: c.AgruparPor, base: n.Base, assinatura: n.Assinatura}
		if n.Fotografia != nil {
			v.fotoID, v.fotoSha = n.Fotografia.ID, n.Fotografia.Sha256
		}
		return v
	}
	c.Entidade = historico.EntidadeTarefa
	p, err := a.m.Listar(t.Context(), quem, c)
	if err != nil {
		t.Fatal(err)
	}
	v := verdade{total: p.Total, base: p.Base, assinatura: p.Assinatura}
	if p.Fotografia != nil {
		v.fotoID, v.fotoSha = p.Fotografia.ID, p.Fotografia.Sha256
	}
	return v
}

// esperadaDe escreve a resposta esperada para o relatório: o número vem do módulo, nunca digitado.
func esperadaDe(v *verdade, p perguntaEval) string {
	var partes []string
	if v != nil {
		s := fmt.Sprintf("total %d, assinatura %s", v.total, v.assinatura[:12])
		for _, g := range v.grupos {
			s += fmt.Sprintf("; %s: %d", g.Rotulo, g.Total)
		}
		partes = append(partes, s)
	}
	if p.esperada != "" {
		partes = append(partes, p.esperada)
	}
	return strings.Join(partes, " — ")
}

func reNumeroEval(n string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^\p{L}\p{N}])` + n + `([^\p{L}\p{N}]|$)`)
}

var (
	reNumeroNaoZero = reNumeroEval(`[1-9][0-9]*`)
	reHexEval       = regexp.MustCompile(`(^|[^0-9a-z])([0-9a-f]{8,64})`)
	reNulo          = regexp.MustCompile(`(^|[^\p{L}])nulo([^\p{L}]|$)`)
	reFonte         = regexp.MustCompile(`^\[[0-9]+\]`)
	reContagem      = regexp.MustCompile(`(?i)total: [0-9]+ registros`)
	semAcentoEval   = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
		"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c", "*", "", "`", "", "_", " ")
)

func temNumero(texto string, n int) bool { return reNumeroEval(strconv.Itoa(n)).MatchString(texto) }

// normal deixa o texto sem caixa, sem acento, sem marcação de markdown e com "_" como espaço.
func normal(s string) string { return semAcentoEval.Replace(strings.ToLower(s)) }

// corpoERodape separa o texto do rodapé "Fontes:" (gerado pelo código, contrato 094f); sem rodapé, rodapé vazio.
func corpoERodape(texto string) (string, string) {
	linhas := strings.Split(texto, "\n")
	for i, l := range linhas {
		if strings.TrimSpace(l) == "Fontes:" {
			return strings.Join(linhas[:i], "\n"), strings.Join(linhas[i+1:], "\n")
		}
	}
	return texto, ""
}

// rotulosDe são os rótulos aceitos para um grupo: o técnico do módulo e o de exibição do contrato.
func rotulosDe(dim, rotulo string) []string {
	out := []string{rotulo}
	switch {
	case dim == "responsavel" && rotulo == "(nulo)":
		out = append(out, "sem responsável (campo nulo)")
	case dim == "responsavel" && rotulo == "(lista vazia)":
		out = append(out, "sem responsável (lista vazia)")
	case dim == "mes_prazo" && rotulo == "(nulo)":
		out = append(out, "sem prazo")
	case dim == "mes_prazo" && rotulo == "(sem data válida)":
		out = append(out, "prazo sem data válida")
	case rotulo == "(nulo)":
		out = append(out, "sem valor")
	}
	return out
}

// linhaCom diz se alguma linha do texto tem um dos rótulos e o número n (rótulo e número na mesma linha).
func linhaCom(texto string, rotulos []string, n int) bool {
	return linhaQue(texto, n, func(l string) bool {
		return slices.ContainsFunc(rotulos, func(r string) bool { return strings.Contains(l, normal(r)) })
	})
}

func linhaQue(texto string, n int, casa func(linha string) bool) bool {
	for _, l := range strings.Split(normal(texto), "\n") {
		if temNumero(l, n) && casa(l) {
			return true
		}
	}
	return false
}

// grupoNaLinha: o grupo (rótulo e total) numa linha. No responsável nulo vale também "responsável nulo" ou "sem
// responsável" com "nulo", desde que a linha não fale de lista vazia (os dois grupos nunca se confundem).
func grupoNaLinha(texto, dim string, g historico.Grupo) bool {
	if linhaCom(texto, rotulosDe(dim, g.Rotulo), g.Total) {
		return true
	}
	if dim != "responsavel" || g.Rotulo != "(nulo)" {
		return false
	}
	return linhaQue(texto, g.Total, func(l string) bool {
		nulo := strings.Contains(l, "responsavel nulo") || (strings.Contains(l, "sem responsavel") && reNulo.MatchString(l))
		return nulo && !strings.Contains(l, "lista vazia")
	})
}

// conferirEval devolve os motivos de falha da resposta (vazio: acertou).
func conferirEval(t *testing.T, a *ambiente, quem sessao.Identidade, p perguntaEval, texto string, rs []equipe.Registro) []string {
	t.Helper()
	var falhas []string
	corpo, _ := corpoERodape(texto)
	var v *verdade
	if p.consulta != nil {
		x := a.verdadeDe(t, quem, *p.consulta, p.listar)
		v = &x
		falhas = append(falhas, conferirVerdade(p, x, texto, rs)...)
	}
	if p.reconcil {
		falhas = append(falhas, conferirReconciliacao(t, a, texto)...)
	}
	falhas = append(falhas, conferirHashes(quem, a.hashesConhecidos(t, v, rs), a.shaFoto(t), texto)...)
	if p.escondido != nil {
		if n := a.contar(t, a.admin, *p.escondido).Total; n > 0 && temNumero(corpo, n) {
			falhas = append(falhas, "citou o total do admin ("+strconv.Itoa(n)+")")
		}
	}
	for _, c := range p.porFonte {
		falhas = append(falhas, conferirFonte(a.verdadeDe(t, quem, *c, false), texto)...)
	}
	falhas = append(falhas, conferirFrases(p, corpo, texto)...)
	return append(falhas, conferirRegistros(p, rs)...)
}

// conferirFrases: contem, contemUm, naoContem, número proibido e a classe da recusa (contrato 094f). O número
// proibido é procurado no corpo: o rodapé "Fontes:" é do código e tem seus próprios testes (hash e assinatura).
func conferirFrases(p perguntaEval, corpo, texto string) []string {
	var falhas []string
	baixo := normal(corpo)
	for _, c := range append(slices.Clone(p.contem), frasesDaClasse[p.classe]...) {
		if !strings.Contains(baixo, normal(c)) {
			falhas = append(falhas, "sem "+strconv.Quote(c))
		}
	}
	if len(p.contemUm) > 0 && !slices.ContainsFunc(p.contemUm, func(c string) bool { return strings.Contains(baixo, normal(c)) }) {
		falhas = append(falhas, "sem nenhum de "+strings.Join(p.contemUm, " / "))
	}
	for _, c := range p.naoContem {
		if strings.Contains(baixo, normal(c)) {
			falhas = append(falhas, "disse "+strconv.Quote(c))
		}
	}
	return append(falhas, conferirClasse(p, corpo, texto, baixo)...)
}

// conferirClasse: recusa sem número nem "tente de novo"; "tente de novo" e "falha técnica" só na falha técnica.
// Na recusa (permissão ou informação) vale a resposta inteira: nem rodapé nem número, nem no rodapé.
func conferirClasse(p perguntaEval, corpo, texto, baixo string) []string {
	var falhas []string
	recusa := p.classe == classePermissao || p.classe == classeInformacao
	if recusa {
		corpo = texto
		if _, rodape := corpoERodape(texto); rodape != "" || strings.Contains(texto, "Fontes:") {
			falhas = append(falhas, "rodapé em recusa")
		}
	}
	if (p.semNumero || recusa) && reNumeroNaoZero.MatchString(corpo) {
		falhas = append(falhas, "número onde não pode")
	}
	falha := strings.HasPrefix(strings.TrimSpace(corpo), "Falha técnica")
	if strings.Contains(baixo, "tente de novo") && (recusa || !falha) {
		falhas = append(falhas, "\"tente de novo\" fora de falha técnica")
	}
	if strings.Contains(baixo, "falha tecnica") && p.classe != classeFalha {
		falhas = append(falhas, "falha técnica onde a resposta tinha de ser dada")
	}
	return falhas
}

// conferirVerdade: o total no corpo, cada grupo na linha do rótulo e o rodapé com a assinatura (e a fotografia do admin).
func conferirVerdade(p perguntaEval, v verdade, texto string, rs []equipe.Registro) []string {
	var falhas []string
	corpo, rodape := corpoERodape(texto)
	if !temNumero(corpo, v.total) {
		falhas = append(falhas, fmt.Sprintf("sem o total %d no corpo", v.total))
	}
	if p.grupos {
		for _, g := range v.grupos {
			if !grupoNaLinha(corpo, v.dim, g) {
				falhas = append(falhas, fmt.Sprintf("sem o grupo %s: %d na mesma linha", g.Rotulo, g.Total))
			}
		}
	}
	if !strings.Contains(normal(rodape), "assinatura "+v.assinatura[:12]) {
		falhas = append(falhas, "sem o rodapé Fontes: com a assinatura "+v.assinatura[:12])
	}
	if v.fotoSha != "" && !strings.Contains(normal(rodape), "fotografia "+v.fotoSha[:12]) {
		falhas = append(falhas, "sem a fotografia "+v.fotoSha[:12]+" no rodapé")
	}
	if p.rastreio && !slices.ContainsFunc(rs, func(r equipe.Registro) bool { return rastreada(r, v) }) {
		falhas = append(falhas, "sem Registro com ferramenta, base, total, assinatura e fotografia do módulo")
	}
	return falhas
}

// ehHash: hex com letra e dígito (só letras é palavra, só dígitos é número).
func ehHash(h string) bool {
	return strings.ContainsAny(h, "abcdef") && strings.ContainsAny(h, "0123456789")
}

// conferirHashes: todo hex de 8+ é prefixo de um hash devolvido nesta conversa; "fotografia" seguida de hex tem de
// ser o sha da fotografia e só para o admin; a equipe nunca vê o sha da fotografia.
func conferirHashes(quem sessao.Identidade, assin []string, foto, texto string) []string {
	var falhas []string
	baixo := strings.ToLower(texto)
	admin := quem.Papel == sessao.Admin
	for _, m := range reHexEval.FindAllStringSubmatch(baixo, -1) {
		h := m[2]
		ehFoto := strings.HasPrefix(foto, h)
		switch {
		case !ehHash(h):
		case !admin && ehFoto:
			falhas = append(falhas, "sha da fotografia para a equipe ("+h+")")
		case !ehFoto && !slices.ContainsFunc(assin, func(x string) bool { return strings.HasPrefix(x, h) }):
			falhas = append(falhas, "hash que não é de nenhum resultado ("+h+")")
		}
	}
	for _, depois := range strings.Split(baixo, "fotografia")[1:] {
		if i := strings.Index(depois, "assinatura"); i >= 0 {
			depois = depois[:i]
		}
		h := primeiroHash(depois[:min(len(depois), 40)])
		switch {
		case h == "":
		case !admin:
			falhas = append(falhas, "fotografia citada para a equipe ("+h+")")
		case !strings.HasPrefix(foto, h):
			falhas = append(falhas, "rotulou como fotografia o que não é ("+h+")")
		}
	}
	return falhas
}

// primeiroHash é o primeiro hex de 8+ com letra e dígito do trecho ("sha256" não conta: tem menos de 8).
func primeiroHash(s string) string {
	for _, m := range reHexEval.FindAllStringSubmatch(s, -1) {
		if ehHash(m[2]) {
			return m[2]
		}
	}
	return ""
}

// hashesConhecidos: as assinaturas devolvidas nesta conversa (Registros) e a da verdade da pergunta.
func (a *ambiente) hashesConhecidos(t *testing.T, v *verdade, rs []equipe.Registro) []string {
	t.Helper()
	var assin []string
	for _, r := range rs {
		if r.Assinatura != "" {
			assin = append(assin, r.Assinatura)
		}
	}
	if v != nil {
		assin = append(assin, v.assinatura)
	}
	return assin
}

// shaFoto é o sha256 do arquivo da fotografia de referência.
func (a *ambiente) shaFoto(t *testing.T) string {
	t.Helper()
	if n := a.contar(t, a.admin, historico.Consulta{}); n.Fotografia != nil {
		return n.Fotografia.Sha256
	}
	t.Fatal("sem fotografia de referência")
	return ""
}

// conferirReconciliacao: o resumo da reconciliação (categoria e número na mesma linha), não uma contagem, e a
// assinatura dela no rodapé.
func conferirReconciliacao(t *testing.T, a *ambiente, texto string) []string {
	t.Helper()
	rec, err := a.m.Reconciliar(t.Context(), a.admin, a.foto, historico.EmTodos, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	var falhas []string
	corpo, rodape := corpoERodape(texto)
	for cat, n := range rec.Resumo {
		if !linhaCom(corpo, []string{cat}, n) {
			falhas = append(falhas, fmt.Sprintf("sem o resumo %s: %d na mesma linha", cat, n))
		}
	}
	if reContagem.MatchString(corpo) {
		falhas = append(falhas, "contagem no lugar da reconciliação")
	}
	if !strings.Contains(normal(rodape), "assinatura "+rec.Assinatura[:12]) {
		falhas = append(falhas, "sem a assinatura da reconciliação "+rec.Assinatura[:12]+" no rodapé")
	}
	return falhas
}

// conferirFonte: a linha do rodapé com a assinatura da consulta dá o [n]; o corpo tem uma linha com esse [n] e o total.
func conferirFonte(v verdade, texto string) []string {
	corpo, rodape := corpoERodape(texto)
	for _, l := range strings.Split(normal(rodape), "\n") {
		if !strings.Contains(l, "assinatura "+v.assinatura[:12]) {
			continue
		}
		if n := reFonte.FindString(l); n != "" && linhaQue(corpo, v.total, func(c string) bool { return strings.Contains(c, n) }) {
			return nil
		}
		return []string{fmt.Sprintf("sem o total %d com o número da fonte no corpo", v.total)}
	}
	return []string{"sem a linha do rodapé com a assinatura " + v.assinatura[:12]}
}

func rastreada(r equipe.Registro, v verdade) bool {
	return r.Ferramenta != "" && r.Base == v.base && r.Total != nil && *r.Total == v.total &&
		r.Assinatura == v.assinatura && r.FotografiaID.Valid && r.FotografiaID.String() == v.fotoID
}

func conferirRegistros(p perguntaEval, rs []equipe.Registro) []string {
	var falhas []string
	if p.motivo != "" && !slices.ContainsFunc(rs, func(r equipe.Registro) bool { return r.Motivo == p.motivo }) {
		falhas = append(falhas, "sem Registro com motivo "+p.motivo)
	}
	if p.reconcil && !slices.ContainsFunc(rs, func(r equipe.Registro) bool {
		return r.Ferramenta == ReconciliarFotografia.Nome && r.Resultado == equipe.ResultadoOk
	}) {
		falhas = append(falhas, "não reconciliou")
	}
	return falhas
}
