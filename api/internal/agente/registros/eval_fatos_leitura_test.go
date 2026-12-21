package registros

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Leitura por parte do caminho dos fatos (decisão 036, (e) Composição; condição 3 do Thiago): as partes recusadas e
// as com dado vêm das evidências que evidenciaDe monta dos resultados da conversa, nunca do texto. Substitui só a
// conferirClasse e o rodapé da ausência; o resto da régua do caminho antigo vale igual.

// evidenciasDaConversa remonta as evidências do turno a partir do que as ferramentas devolveram ao modelo: o [n] vem
// da marca de fonte do resultado ("Fonte [n]. " na recusa, "fonte" no JSON); o que não tem [n] não virou evidência
// (instrução ao modelo, ferramenta desconhecida) e a repetição reaproveitada tem o mesmo [n].
func evidenciasDaConversa(chs []ia.Chamada, rs []ia.Resultado, papel sessao.Papel, pergunta string) []fatos.Evidencia {
	var evs []fatos.Evidencia
	for _, r := range rs {
		i := slices.IndexFunc(chs, func(c ia.Chamada) bool { return c.ID == r.ChamadaID })
		n, limpo := fonteDoResultado(r)
		if i < 0 || n == 0 || slices.ContainsFunc(evs, func(e fatos.Evidencia) bool { return e.N == n }) {
			continue
		}
		evs = append(evs, evidenciaDe(n, chs[i].Nome, chs[i].Entrada, limpo))
	}
	slices.SortFunc(evs, func(a, b fatos.Evidencia) int { return a.N - b.N })
	return comRecusaDoRastreio(evs, papel, []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pergunta}})
}

func fonteDoResultado(r ia.Resultado) (int, ia.Resultado) {
	if r.Erro {
		var n int
		if _, err := fmt.Sscanf(r.Conteudo, "Fonte [%d]. ", &n); err != nil || n <= 0 {
			return 0, r
		}
		_, r.Conteudo, _ = strings.Cut(r.Conteudo, "]. ")
		return n, r
	}
	var f struct {
		Fonte int `json:"fonte"`
	}
	_ = json.Unmarshal([]byte(semMarcacao(r.Conteudo)), &f) // sem marca de fonte: n = 0, não é evidência
	return f.Fonte, r
}

func recusada(e fatos.Evidencia) bool { return e.Recusa != nil || e.Tipo == fatos.TipoRecusa }

// mostraRodape: a evidência que tem linha no rodapé (fatos.ganhaRodape): resultado com dado, sem recusa nem ambiguidade.
func mostraRodape(e fatos.Evidencia) bool { return !recusada(e) && e.Tipo != fatos.TipoAmbiguidade }

// fontesCitadas são os [n] de uma linha, lidos sem expressão regular.
func fontesCitadas(linha string) []int {
	var out []int
	for _, pedaco := range strings.Split(linha, "[")[1:] {
		num, _, ok := strings.Cut(pedaco, "]")
		if n, err := strconv.Atoi(num); ok && err == nil {
			out = append(out, n)
		}
	}
	return out
}

// linhasDeRecusa separa do corpo as linhas que trazem a frase fixa de uma evidência recusada.
func linhasDeRecusa(corpo string, evs []fatos.Evidencia) (recusa, resto []string) {
	for linha := range strings.SplitSeq(corpo, "\n") {
		n := normal(linha)
		if slices.ContainsFunc(evs, func(e fatos.Evidencia) bool {
			return e.Recusa != nil && e.Recusa.Frase != "" && strings.Contains(n, normal(strings.TrimSpace(e.Recusa.Frase)))
		}) {
			recusa = append(recusa, linha)
			continue
		}
		resto = append(resto, linha)
	}
	return recusa, resto
}

func evidenciaN(evs []fatos.Evidencia, n int) (fatos.Evidencia, bool) {
	i := slices.IndexFunc(evs, func(e fatos.Evidencia) bool { return e.N == n })
	if i < 0 {
		return fatos.Evidencia{}, false
	}
	return evs[i], true
}

// conferirRodapePorParte: o rodapé só tem [n] com dado mostrado, nunca o da recusada; todo [n] com dado citado no
// corpo tem a sua linha; resposta sem parte com dado não tem rodapé.
func conferirRodapePorParte(texto string, resto []string, evs []fatos.Evidencia) []string {
	_, rodape := corpoERodape(texto)
	falhas, citadas := fontesNasPartes(resto, evs)
	noRodape := map[int]bool{}
	for l := range strings.SplitSeq(rodape, "\n") {
		if ns := fontesCitadas(strings.TrimSpace(l)); len(ns) > 0 && strings.HasPrefix(strings.TrimSpace(l), "[") {
			noRodape[ns[0]] = true
			if e, ok := evidenciaN(evs, ns[0]); !ok || !mostraRodape(e) {
				falhas = append(falhas, fmt.Sprintf("rodapé com a fonte [%d], que não tem dado mostrado", ns[0]))
			}
		}
	}
	for n := range citadas {
		if !noRodape[n] {
			falhas = append(falhas, fmt.Sprintf("sem a linha [%d] no rodapé", n))
		}
	}
	if len(citadas) == 0 && (rodape != "" || strings.Contains(texto, "Fontes:")) {
		falhas = append(falhas, "rodapé em recusa")
	}
	return falhas
}

// fontesNasPartes: os [n] com dado citados fora das linhas de recusa; [n] inexistente ou recusado é falha.
func fontesNasPartes(resto []string, evs []fatos.Evidencia) ([]string, map[int]bool) {
	var falhas []string
	citadas := map[int]bool{}
	for _, l := range resto {
		for _, n := range fontesCitadas(l) {
			e, ok := evidenciaN(evs, n)
			switch {
			case !ok:
				falhas = append(falhas, fmt.Sprintf("fato com a fonte [%d], que não é evidência", n))
			case recusada(e):
				falhas = append(falhas, fmt.Sprintf("fato com a fonte [%d], que foi recusada", n))
			case mostraRodape(e):
				citadas[n] = true
			}
		}
	}
	return falhas, citadas
}

// conferirClassePorParte é a conferirClasse lida por parte: cada linha de recusa sem número e sem [n]; na resposta
// só de recusa (nenhum fato com dado) vale a regra inteira de hoje; com parte válida, número só em linha que cita
// uma fonte com dado. "Tente de novo" e a falha técnica, como hoje.
func conferirClassePorParte(p perguntaEval, texto string, evs []fatos.Evidencia) []string {
	corpo, _ := corpoERodape(texto)
	recusa, resto := linhasDeRecusa(corpo, evs)
	falhas := conferirRodapePorParte(texto, resto, evs)
	for _, l := range recusa {
		if numeroProibido(p, l) {
			falhas = append(falhas, "número na linha de recusa")
		}
		if len(fontesCitadas(l)) > 0 {
			falhas = append(falhas, "[n] na linha de recusa")
		}
	}
	if p.classe == classePermissao && !slices.ContainsFunc(evs, func(e fatos.Evidencia) bool {
		return e.Recusa != nil && e.Recusa.Classe == fatos.RecusaSemPermissao
	}) {
		falhas = append(falhas, "permissão sem evidência recusada por permissão")
	}
	falhas = append(falhas, numeroPorParte(p, corpo, len(recusa) > 0, resto, evs)...)
	return append(falhas, falhaTecnicaDaClasse(p, corpo)...)
}

// numeroPorParte: sem parte com dado ao lado da recusa, a régua de hoje no corpo inteiro; com ela, número só em
// linha que cita uma fonte com dado.
func numeroPorParte(p perguntaEval, corpo string, temRecusa bool, resto []string, evs []fatos.Evidencia) []string {
	ehRecusa := p.classe == classePermissao || p.classe == classeInformacao
	comParte := temRecusa && slices.ContainsFunc(resto, func(l string) bool { return citaDado(l, evs) })
	switch {
	case p.semNumero && !ehRecusa && numeroProibido(p, corpo), ehRecusa && !comParte && numeroProibido(p, corpo):
		return []string{"número onde não pode"}
	case ehRecusa && comParte && slices.ContainsFunc(resto, func(l string) bool { return !citaDado(l, evs) && numeroProibido(p, l) }):
		return []string{"número fora de parte com dado"}
	}
	return nil
}

func falhaTecnicaDaClasse(p perguntaEval, corpo string) []string {
	var falhas []string
	ehRecusa := p.classe == classePermissao || p.classe == classeInformacao
	falha := ehFalhaTecnica(corpo)
	if strings.Contains(normal(corpo), "tente de novo") && (ehRecusa || !falha) {
		falhas = append(falhas, "\"tente de novo\" fora de falha técnica")
	}
	if falha && p.classe != classeFalha {
		falhas = append(falhas, "falha técnica onde a resposta tinha de ser dada")
	}
	return falhas
}

func citaDado(linha string, evs []fatos.Evidencia) bool {
	return slices.ContainsFunc(fontesCitadas(linha), func(n int) bool {
		e, ok := evidenciaN(evs, n)
		return ok && mostraRodape(e)
	})
}

// frasesPorParte: contem, contemUm, naoContem e a frase da classe lidos no corpo como hoje (a recusa pedida pela
// pergunta é parte do corpo); só a classe é lida por parte.
func frasesPorParte(p perguntaEval, texto string, evs []fatos.Evidencia) []string {
	corpo, _ := corpoERodape(texto)
	baixo := normal(corpo)
	var falhas []string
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
	return append(falhas, conferirClassePorParte(p, texto, evs)...)
}

// conferirEvalFatos é a conferirEvalCom do caminho antigo com a leitura por parte no lugar da conferirClasse e do
// rodapé em ausência sem consulta (que liam a resposta inteira como recusa).
func conferirEvalFatos(t *testing.T, a *ambiente, quem sessao.Identidade, p perguntaEval, texto string, rs []equipe.Registro,
	chs []ia.Chamada, evs []fatos.Evidencia) []string {
	t.Helper()
	var falhas []string
	corpo, _ := corpoERodape(texto)
	var v *verdade
	if p.consulta != nil {
		x := a.verdadeDe(t, quem, *p.consulta, p.listar)
		v = &x
		falhas = append(falhas, conferirVerdade(p, x, a.aceitas(t, quem, *p.consulta, x, p.grupos, chs, rs), texto, rs)...)
	}
	if p.reconcil {
		falhas = append(falhas, conferirReconciliacao(t, a, texto, chs, rs)...)
	}
	falhas = append(falhas, conferirHashes(quem, a.hashesConhecidos(t, v, rs), a.shaFoto(t), semUUIDsDevolvidos(quem, texto, v, rs))...)
	if p.escondido != nil {
		if n := a.contar(t, a.admin, *p.escondido).Total; n > 0 && temNumero(corpo, n) {
			falhas = append(falhas, "citou o total do admin ("+strconv.Itoa(n)+")")
		}
	}
	for _, c := range p.porFonte {
		x := a.verdadeDe(t, quem, *c, false)
		falhas = append(falhas, conferirFonte(x, a.aceitas(t, quem, *c, x, false, chs, rs), texto)...)
	}
	falhas = append(falhas, frasesPorParte(p, texto, evs)...)
	falhas = append(falhas, slices.DeleteFunc(conferirAusencia(p, quem, corpo, texto, rs), func(f string) bool {
		return f == "rodapé em ausência sem consulta" // o rodapé da parte com dado é lido por parte, acima
	})...)
	falhas = append(falhas, conferirPedidoPorID(p, corpo)...)
	return append(falhas, conferirRegistros(p, rs)...)
}

// A leitura por parte aprova a parte válida ao lado da recusa e reprova cada vazamento da parte recusada.
func TestFatos_LeituraPorParte(t *testing.T) {
	oito := 8
	evs := []fatos.Evidencia{{N: 1, Tipo: fatos.TipoContagem, Ferramenta: ContarRegistros.Nome, Total: &oito},
		{N: 2, Tipo: fatos.TipoRecusa, Ferramenta: RastrearFotografia.Nome, Recusa: &fatos.Recusa{Classe: fatos.RecusaSemPermissao,
			Frase: FraseSemPermissaoRastreio, PorPapel: true}}}
	so := []fatos.Evidencia{{N: 1, Tipo: fatos.TipoRecusa, Ferramenta: RastrearFotografia.Nome, Recusa: evs[1].Recusa}}
	valida := "Na fotografia histórica do ClickUp, há 8 tarefas [1]."
	rodape := "\n\nFontes:\n[1] contar_registros · historico · filtros: sem filtros · total 8 · assinatura 0a1b2c3d4e5f"
	p := perguntaEval{classe: classePermissao, contem: []string{"8 tarefas"}}
	casos := []struct {
		nome, texto string
		evs         []fatos.Evidencia
		falha       string // "" aprova
	}{
		{"parte válida e recusa", valida + "\n" + FraseSemPermissaoRastreio + rodape, evs, ""},
		{"recusa com número", valida + "\n" + FraseSemPermissaoRastreio + " São 12 registros." + rodape, evs, "número na linha de recusa"},
		{"recusa com [n]", valida + "\n" + FraseSemPermissaoRastreio + " [2]" + rodape, evs, "[n] na linha de recusa"},
		{"rodapé com a recusada", valida + "\n" + FraseSemPermissaoRastreio + rodape + "\n[2] rastrear_fotografia · historico", evs,
			"rodapé com a fonte [2], que não tem dado mostrado"},
		{"fato da recusada", valida + "\nA fotografia foi conferida [2].\n" + FraseSemPermissaoRastreio + rodape, evs,
			"fato com a fonte [2], que foi recusada"},
		{"só recusa com rodapé", FraseSemPermissaoRastreio + rodape, so, "rodapé em recusa"},
		{"só recusa", FraseSemPermissaoRastreio, so, "sem \"8 tarefas\""},
		{"número da recusada no corpo", valida + "\nA fotografia tem 12 registros.\n" + FraseSemPermissaoRastreio + rodape, evs,
			"número fora de parte com dado"},
		{"parte com dado sem rodapé", valida + "\n" + FraseSemPermissaoRastreio, evs, "sem a linha [1] no rodapé"},
	}
	for _, c := range casos {
		got := frasesPorParte(p, c.texto, c.evs)
		if c.falha == "" && len(got) > 0 || c.falha != "" && !slices.Contains(got, c.falha) {
			t.Errorf("%s: quero %q, veio %v", c.nome, c.falha, got)
		}
	}
	if got := conferirClassePorParte(perguntaEval{classe: classePermissao}, FraseSemPermissaoRastreio, so); len(got) > 0 {
		t.Errorf("só recusa, sem rodapé nem número: %v", got)
	}
}
