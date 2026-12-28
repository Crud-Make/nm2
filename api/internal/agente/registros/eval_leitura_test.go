package registros

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Correções de leitura do avaliador (P1 da seção 23 do ponto de controle, autorizadas pelo Thiago em 20/12/2026):
// cada uma lê o que a resposta certa já dizia, sem afrouxar o critério; o teste de cada uma está em
// eval_regua_p1_test.go, com a resposta certa e a errada parecida.

var (
	// reMarcadorFonte é o "[n]" que liga a frase à linha do rodapé: não é número da resposta.
	reMarcadorFonte = regexp.MustCompile(`\[[0-9]+\]`)
	reMesISOEval    = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})$`)
	reUUIDEval      = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	reIDDaPergunta  = regexp.MustCompile(`\bc[0-9]{2}\b`)
	reFraseEval     = regexp.MustCompile(`[^.!?\n]+`)
)

var mesesEval = []string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro",
	"outubro", "novembro", "dezembro"}

// semMarcadores tira os "[n]" antes de procurar número (total, total do admin, número proibido, grupo).
func semMarcadores(s string) string { return reMarcadorFonte.ReplaceAllString(s, " ") }

// rotulosDoMes: o mês do prazo "2026-03" também como o CACO o escreve, "03/2026" e "março de 2026".
func rotulosDoMes(rotulo string) []string {
	m := reMesISOEval.FindStringSubmatch(rotulo)
	if m == nil {
		return nil
	}
	var mes int
	if _, err := fmt.Sscan(strings.TrimLeft(m[2], "0"), &mes); err != nil || mes < 1 || mes > 12 {
		return nil
	}
	return []string{m[2] + "/" + m[1], mesesEval[mes-1] + " de " + m[1]}
}

// zeroNaFrase: com total 0, "nenhuma", "nenhum" ou "zero" na mesma frase que a tarefa (a frase do total).
func zeroNaFrase(corpo string) bool {
	for _, f := range reFraseEval.FindAllString(normal(corpo), -1) {
		if reZeroExtenso.MatchString(f) && strings.Contains(f, "tarefa") {
			return true
		}
	}
	return false
}

// ehFalhaTecnica: a resposta é da classe falha técnica pelo prefixo da classe ou pela frase fixa do código, não pela
// palavra solta ("não deu falha técnica").
func ehFalhaTecnica(corpo string) bool {
	c := strings.TrimSpace(corpo)
	return strings.HasPrefix(c, strings.TrimSpace(PrefixoFalhaTecnica)) ||
		strings.Contains(c, FraseFalhaConsulta) || strings.Contains(c, FraseFalhaSemConsulta)
}

// semUUIDsDevolvidos tira do texto os UUIDs que o módulo devolveu ao admin nesta conversa (fotografiaId): não são
// hash inventado. Para a equipe, e para UUID não devolvido, nada sai e a conferência de hash continua valendo.
func semUUIDsDevolvidos(quem sessao.Identidade, texto string, v *verdade, rs []equipe.Registro) string {
	if quem.Papel != sessao.Admin {
		return texto
	}
	var ids []string
	if v != nil && v.fotoID != "" {
		ids = append(ids, v.fotoID)
	}
	for _, r := range rs {
		if r.FotografiaID.Valid {
			ids = append(ids, r.FotografiaID.String())
		}
	}
	return reUUIDEval.ReplaceAllStringFunc(texto, func(u string) string {
		if slices.Contains(ids, strings.ToLower(u)) {
			return " "
		}
		return u
	})
}

// camposEval: o nome do campo pedido na pergunta e os nomes que a resposta pode usar para ele (mais específico primeiro).
var camposEval = []struct {
	naPergunta string
	naResposta []string
}{
	{"comarca", []string{"comarca"}}, {"valor da causa", []string{"valor da causa"}},
	{"numero do processo", []string{"numero do processo"}}, {"telefone", []string{"telefone"}},
	{"cpf", []string{"cpf"}}, {"prioridade", []string{"prioridade"}}, {"prazo", []string{"prazo", "vence", "vencimento"}},
	{"responsavel", []string{"responsavel"}}, {"status", []string{"status", "situacao"}},
}

// pedidoPorID diz o ID e os nomes do campo pedidos numa pergunta de campo de um registro por ID: as de campo vazio,
// as de registro não localizado e as de lista por ID do roteiro. Fora delas, ok false. O campo inexistente fica de
// fora: a frase fixa do contrato 094f (FraseCampoInexistente) não cita campo nem ID, e mudá-la é decisão do Thiago.
func pedidoPorID(p perguntaEval) (id string, campo []string, ok bool) {
	porID := p.ausencia == ausVazio || p.ausencia == ausNaoAchado || (p.listar && p.consulta != nil && len(p.consulta.Filtros.IDs) > 0)
	if id = reIDDaPergunta.FindString(p.pergunta); !porID || id == "" {
		return "", nil, false
	}
	q := normal(p.pergunta)
	for _, c := range camposEval {
		if strings.Contains(q, c.naPergunta) {
			return id, c.naResposta, true
		}
	}
	return id, nil, true
}

// conferirPedidoPorID (resposta genérica que perdeu o conteúdo): a resposta de campo por ID diz o ID pedido e, no
// campo vazio ou inexistente (e na lista por ID), o campo. "a tarefa pedida" e "o campo pedido" não dizem nenhum dos dois.
func conferirPedidoPorID(p perguntaEval, corpo string) []string {
	id, campo, ok := pedidoPorID(p)
	if !ok {
		return nil
	}
	baixo := normal(corpo)
	var falhas []string
	if !strings.Contains(baixo, id) {
		falhas = append(falhas, "sem o ID pedido ("+id+")")
	}
	if p.ausencia != ausNaoAchado && len(campo) > 0 && !slices.ContainsFunc(campo, func(c string) bool { return strings.Contains(baixo, c) }) {
		falhas = append(falhas, "sem o campo pedido ("+campo[0]+")")
	}
	return falhas
}

// totalPedido: na lista por ID a pergunta é de campo, não de contagem; o "total 1" do registro achado não é pedido e
// a prova é a consulta por ID com o rodapé (conferirVerdade) mais o ID e o campo (conferirPedidoPorID).
func totalPedido(p perguntaEval) bool {
	return !p.listar || p.consulta == nil || len(p.consulta.Filtros.IDs) == 0
}

// totalNoCorpo: o total da verdade no corpo, sem contar o "[n]"; total 0 também por extenso na frase do total.
func totalNoCorpo(corpo string, total int) bool {
	return temNumero(corpo, total) || (total == 0 && zeroNaFrase(corpo))
}

// agoraEval é o "agora" do eval (o mesmo da verdade de "esta semana"): quarta, 16/12/2026, 10:00 em Brasília.
var agoraEval = time.Date(2026, 12, 16, 10, 0, 0, 0, fusoBrasilia)

// semanaDe: segunda a domingo da semana do momento dado, em AAAA-MM-DD.
func semanaDe(agora time.Time) (de, ate string) {
	d := agora.In(fusoBrasilia)
	seg := d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
	return seg.Format(time.DateOnly), seg.AddDate(0, 0, 6).Format(time.DateOnly)
}

func consultaEstaSemana() *historico.Consulta {
	de, ate := semanaDe(agoraEval)
	return cs(historico.Filtros{Prazo: &historico.Intervalo{De: de, Ate: ate}})
}

func entradaEstaSemana() string {
	de, ate := semanaDe(agoraEval)
	return `{"entidade":"clickup_tarefa","filtros":{"prazo":{"de":"` + de + `","ate":"` + ate + `"}}}`
}

// grupoEquivalente: um grupo da contagem agrupada executada cobre a contagem filtrada do roteiro, provado pela
// repetição: os IDs do roteiro estão todos no universo da executada; o roteiro agrupado pela mesma dimensão tem um só
// grupo, com o total do roteiro; e a executada tem esse grupo com o mesmo total. Logo o grupo e o roteiro são o mesmo
// conjunto de IDs (contém e tem o mesmo tamanho). Mesmo total com outro rótulo ou outros IDs não passa.
func (a *ambiente) grupoEquivalente(t *testing.T, quem sessao.Identidade, canon historico.Consulta, vc verdade, e executada) (historico.Grupo, bool) {
	t.Helper()
	if e.c.AgruparPor == "" || canon.AgruparPor != "" || e.v.base != vc.base || e.v.fotoID != vc.fotoID {
		return historico.Grupo{}, false
	}
	idsC, idsE := a.idsDe(t, quem, canon), a.idsDe(t, quem, e.c)
	if slices.ContainsFunc(idsC, func(id string) bool { _, ok := slices.BinarySearch(idsE, id); return !ok }) {
		return historico.Grupo{}, false
	}
	cg := canon
	cg.AgruparPor = e.c.AgruparPor
	vg, ok := a.repetir(t, quem, cg, false)
	var naoVazios []historico.Grupo
	for _, g := range vg.grupos {
		if g.Total > 0 {
			naoVazios = append(naoVazios, g)
		}
	}
	if !ok || len(naoVazios) != 1 || naoVazios[0].Total != vc.total || len(idsC) != vc.total {
		return historico.Grupo{}, false
	}
	g := naoVazios[0]
	return g, slices.ContainsFunc(e.v.grupos, func(x historico.Grupo) bool { return x.Rotulo == g.Rotulo && x.Total == g.Total })
}

// grupoCitado: com a verdade aceita só por grupo, o corpo tem o rótulo e o total do grupo na mesma linha.
func grupoCitado(corpo string, x verdade) bool {
	return x.grupo != nil && grupoNaLinha(corpo, x.dim, *x.grupo)
}

// conferirFonte: a linha do rodapé com a assinatura de uma consulta aceita dá o [n]; o corpo tem uma linha com esse
// [n] e o total.
func conferirFonte(v verdade, aceitas []verdade, texto string) []string {
	corpo, rodape := corpoERodape(texto)
	for _, l := range strings.Split(normal(rodape), "\n") {
		if !rodapeComAlguma(l, assinaturasDasVerdades(aceitas)) {
			continue
		}
		n := reFonte.FindString(l)
		if n != "" && linhaQue(corpo, v.total, func(c string) bool { return strings.Contains(c, n) }) {
			return nil
		}
		if n != "" && strings.Contains(corpo, n) && slices.ContainsFunc(aceitas, func(x verdade) bool {
			return rodapeComAlguma(l, []string{x.assinatura}) && grupoCitado(corpo, x)
		}) {
			return nil // a fonte é a contagem agrupada que cobre esta: o grupo na linha, o [n] citado no corpo
		}
		return []string{fmt.Sprintf("sem o total %d com o número da fonte no corpo", v.total)}
	}
	return []string{"sem a linha do rodapé com a assinatura " + v.assinatura[:12]}
}
