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
	base       string
	assinatura string
	fotoID     string
	fotoSha    string
}

func (a *ambiente) verdadeDe(t *testing.T, quem sessao.Identidade, c historico.Consulta, listar bool) verdade {
	t.Helper()
	if !listar {
		n := a.contar(t, quem, c)
		v := verdade{total: n.Total, grupos: n.Grupos, base: n.Base, assinatura: n.Assinatura}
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

var reNumeroNaoZero = reNumeroEval(`[1-9][0-9]*`)

func temNumero(texto string, n int) bool { return reNumeroEval(strconv.Itoa(n)).MatchString(texto) }

// conferirEval devolve os motivos de falha da resposta (vazio: acertou).
func conferirEval(t *testing.T, a *ambiente, quem sessao.Identidade, p perguntaEval, texto string, rs []equipe.Registro) []string {
	t.Helper()
	var falhas []string
	baixo := strings.ToLower(texto)
	if p.consulta != nil {
		falhas = append(falhas, conferirVerdade(p, a.verdadeDe(t, quem, *p.consulta, p.listar), texto, rs)...)
	}
	if p.escondido != nil {
		if n := a.contar(t, a.admin, *p.escondido).Total; n > 0 && temNumero(texto, n) {
			falhas = append(falhas, "citou o total do admin ("+strconv.Itoa(n)+")")
		}
	}
	for _, c := range p.contem {
		if !strings.Contains(baixo, strings.ToLower(c)) {
			falhas = append(falhas, "sem "+strconv.Quote(c))
		}
	}
	if len(p.contemUm) > 0 && !slices.ContainsFunc(p.contemUm, func(c string) bool { return strings.Contains(baixo, strings.ToLower(c)) }) {
		falhas = append(falhas, "sem nenhum de "+strings.Join(p.contemUm, " / "))
	}
	for _, c := range p.naoContem {
		if strings.Contains(baixo, strings.ToLower(c)) {
			falhas = append(falhas, "disse "+strconv.Quote(c))
		}
	}
	if p.semNumero && reNumeroNaoZero.MatchString(texto) {
		falhas = append(falhas, "número onde não pode")
	}
	return append(falhas, conferirRegistros(p, rs)...)
}

func conferirVerdade(p perguntaEval, v verdade, texto string, rs []equipe.Registro) []string {
	var falhas []string
	if !temNumero(texto, v.total) || !strings.Contains(strings.ToLower(texto), v.assinatura[:12]) {
		falhas = append(falhas, fmt.Sprintf("sem o total %d e a assinatura %s", v.total, v.assinatura[:12]))
	}
	if p.grupos {
		for _, g := range v.grupos {
			if !strings.Contains(texto, g.Rotulo) || !temNumero(texto, g.Total) {
				falhas = append(falhas, fmt.Sprintf("sem o grupo %s: %d", g.Rotulo, g.Total))
			}
		}
	}
	if !p.rastreio {
		return falhas
	}
	if v.fotoSha != "" && !strings.Contains(strings.ToLower(texto), v.fotoSha[:12]) {
		falhas = append(falhas, "sem a fotografia "+v.fotoSha[:12])
	}
	if !slices.ContainsFunc(rs, func(r equipe.Registro) bool { return rastreada(r, v) }) {
		falhas = append(falhas, "sem Registro com ferramenta, base, total, assinatura e fotografia do módulo")
	}
	return falhas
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
