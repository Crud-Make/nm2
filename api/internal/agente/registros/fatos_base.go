package registros

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// FraseBaseAmbigua é fixa: não traz fato nem [n]; com ela nenhuma consulta é feita.
const FraseBaseAmbigua = "Você quer a fotografia histórica do ClickUp ou a base atual do NM (tarefas de hoje)?"

// sinalDeBase é o que a última mensagem da pessoa diz da base, em tokens normalizados (sem expressão regular).
type sinalDeBase struct {
	atual, ambigua bool
}

var (
	termosAtual      = []string{"hoje", "agora", "atual", "atuais"}
	seqsAtual        = [][]string{{"base", "atual"}, {"no", "nm"}, {"do", "nm"}, {"nm", "hoje"}}
	termosHistorico  = []string{"historico", "historica", "fotografia"}
	seqAntesMigracao = []string{"antes", "da", "migracao"}
)

// sinalDe lê a pergunta: sinal de atual liga a base atual pedida pelo modelo; "clickup" com sinal de atual, sem
// histórico, fotografia, NM nem "base atual", é ambíguo (ex.: "quantas tarefas temos hoje no ClickUp?").
func sinalDe(pergunta string) sinalDeBase {
	ts := tokensDe(normalizar(pergunta))
	tem := func(t string) bool { return slices.Contains(ts, t) }
	atual := slices.ContainsFunc(termosAtual, tem) ||
		slices.ContainsFunc(seqsAtual, func(s []string) bool { return contemSeq(ts, s) })
	explicito := slices.ContainsFunc(termosHistorico, tem) || tem("nm") || contemSeq(ts, []string{"base", "atual"}) ||
		contemSeq(ts, seqAntesMigracao)
	return sinalDeBase{atual: atual, ambigua: atual && tem("clickup") && !explicito}
}

// comBasePadrao: sem sinal de atual na pergunta, a consulta que pediu a base atual vai para a histórica. Só estreita:
// nunca troca para a atual; a validação, o papel e as permissões de Chamar seguem iguais. trocou vai para a auditoria.
func comBasePadrao(c ia.Chamada, s sinalDeBase) (ia.Chamada, bool) {
	if s.atual || !slices.Contains([]string{ContarRegistros.Nome, ListarRegistros.Nome, ValoresDosFiltros.Nome}, c.Nome) {
		return c, false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(c.Entrada, &m) != nil {
		return c, false // entrada ilegível: Chamar recusa como hoje
	}
	trocou := false
	for k, v := range m { // json casa "Base" e "BASE" com base: toda grafia da chave é conferida
		var base string
		if strings.EqualFold(k, "base") && json.Unmarshal(v, &base) == nil && base == historico.BaseAtual {
			m[k], trocou = json.RawMessage(`"`+historico.BaseHistorico+`"`), true
		}
	}
	if !trocou {
		return c, false
	}
	nova, err := json.Marshal(m)
	if err != nil {
		return c, false
	}
	c.Entrada = nova
	return c, true
}
