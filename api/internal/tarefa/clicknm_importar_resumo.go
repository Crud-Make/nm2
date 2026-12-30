package tarefa

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Resumo dos dois lados da base (spec 102, cenário 10): um hash curto por campo, sem texto do cliente.

// Campos de ConflitoImportacao.campos.campo no contrato.
const (
	campoTitulo       = "titulo"
	campoDescricao    = "descricao"
	campoStatus       = "status"
	campoPrioridade   = "prioridade"
	campoResponsaveis = "responsaveis"
	campoObservadores = "observadores"
	campoPrazo        = "prazo"
	campoInicio       = "inicio"
	campoEstimativa   = "estimativa"
	campoPontos       = "pontos"
	campoTipo         = "tipo"
	campoLista        = "lista"
	campoPai          = "pai"
	campoTags         = "tags"
	campoChecklists   = "checklists"
	campoPersonaliz   = "camposPersonalizados"
	campoConcluidaEm  = "concluidaEm"
	campoArquivada    = "arquivada"
)

// camposDaTarefa são todos, na ordem do contrato.
var camposDaTarefa = []string{campoTitulo, campoDescricao, campoStatus, campoPrioridade, campoResponsaveis, campoObservadores,
	campoPrazo, campoInicio, campoEstimativa, campoPontos, campoTipo, campoLista, campoPai, campoTags, campoChecklists,
	campoPersonaliz, campoConcluidaEm, campoArquivada}

// Extras da origem, que a comparação ignora: o que as fases seguintes ainda vão gravar, as ligações já feitas (a que
// alguém desfez no NM não volta), as pessoas que não estavam na equipe e, só no conflito, o título do ClickUp.
const (
	extraPendente = "_pendente"
	extraLigadas  = "_ligadas"
	extraSemPar   = "_semPar"
	extraTitulo   = "_titulo"
)

// Pendências da fase de tarefas.
const (
	pendentePai      = "pai"
	pendenteRelacoes = "relacoes"
	pendenteArquivos = "arquivos"
)

// campoDoHistorico traduz o nome no tarefas_historico para o do contrato do conflito.
var campoDoHistorico = map[string]string{"descricao": campoTitulo, "descricaoRica": campoDescricao, "status": campoStatus,
	"statusId": campoStatus, "prioridade": campoPrioridade, "responsaveis": campoResponsaveis, "observadores": campoObservadores,
	"prazo": campoPrazo, "prazoComHora": campoPrazo, "inicio": campoInicio, "estimativaMin": campoEstimativa,
	"pontos": campoPontos, "tipo": campoTipo, "tipoId": campoTipo, "listaId": campoLista, "tarefaPaiId": campoPai, "tags": campoTags,
	"arquivadaEm": campoArquivada}

// camposDoHistorico são os campos do contrato mudados no histórico; o que a importação não grava fica de fora.
func camposDoHistorico(nomes []string) []string {
	var campos []string
	for _, n := range nomes {
		if strings.HasPrefix(n, PrefixoCampo) {
			campos = append(campos, campoPersonaliz)
		} else if c, ok := campoDoHistorico[n]; ok {
			campos = append(campos, c)
		}
	}
	return naOrdemDoContrato(campos)
}

// naOrdemDoContrato tira o repetido e o que não é campo do contrato.
func naOrdemDoContrato(campos []string) []string {
	var out []string
	for _, c := range camposDaTarefa {
		if slices.Contains(campos, c) {
			out = append(out, c)
		}
	}
	return out
}

func camposDiferentes(a, b map[string]string) []string {
	var out []string
	for _, c := range camposDaTarefa {
		if a[c] != b[c] {
			out = append(out, c)
		}
	}
	return out
}

// resumoDe é o hash curto do JSON do valor; nada, texto vazio e lista vazia são o mesmo vazio.
func resumoDe(b []byte) string {
	switch string(b) {
	case "null", `""`, "[]":
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

// resumoDoNM resume o objeto campo → valor que o banco montou.
func resumoDoNM(atual []byte) (map[string]string, error) {
	var valores map[string]json.RawMessage
	if err := json.Unmarshal(atual, &valores); err != nil {
		return nil, fmt.Errorf("estado da tarefa no NM: %w", err)
	}
	r := make(map[string]string, len(valores))
	for campo, v := range valores {
		r[campo] = resumoDe(v)
	}
	return r, nil
}

// resumoDoClickUp resume a tarefa como veio, antes de qualquer conversão: o que o NM corta ou não casa não vira
// mudança. A ordem das listas não conta.
func resumoDoClickUp(t clickup.Tarefa) map[string]string {
	var prioridade string
	if t.Prioridade != nil {
		prioridade = t.Prioridade.Nome
	}
	tags := make([]string, 0, len(t.Tags))
	for _, g := range t.Tags {
		tags = append(tags, strings.ToLower(g.Nome))
	}
	slices.Sort(tags)
	var prazo any
	if d := dataOuNada(t.Prazo); d != nil {
		prazo = []any{d, t.PrazoComHora != nil && *t.PrazoComHora}
	}
	var pontos, arquivada any
	if t.Pontos != nil {
		pontos = *t.Pontos
	}
	if t.Arquivada { // a ativa fica vazia, como na base gravada antes do campo
		arquivada = true
	}
	valores := map[string]any{
		campoTitulo: t.Nome, campoDescricao: strings.TrimSpace(t.DescricaoMarkdown), campoPrioridade: prioridade,
		campoStatus:       cmp.Or(t.Status.ID, strings.ToLower(t.Status.Nome)),
		campoResponsaveis: idsDasPessoas(t.Responsaveis), campoObservadores: idsDasPessoas(t.Observadores),
		campoPrazo: prazo, campoInicio: dataOuNada(t.Inicio), campoEstimativa: dataOuNada(t.EstimativaMs), campoPontos: pontos,
		campoTipo: tipoExterno(t), campoLista: []clickup.ID{t.Lista.ID, t.Espaco.ID}, campoPai: t.Pai, campoTags: tags,
		campoChecklists: checklistsCanonicos(t.Checklists), campoPersonaliz: camposCanonicos(t.Campos),
		campoConcluidaEm: dataOuNada(cmp.Or(t.Fechada, t.Feita)), campoArquivada: arquivada,
	}
	r := make(map[string]string, len(valores))
	for campo, v := range valores {
		b, _ := json.Marshal(v) // só texto, número, booleano e lista deles
		r[campo] = resumoDe(b)
	}
	return r
}

// dataOuNada: zero e nulo são a mesma falta de valor.
func dataOuNada(n *clickup.Numero) any {
	if n == nil || *n <= 0 {
		return nil
	}
	return int64(*n)
}

func idsDasPessoas(us []clickup.Usuario) []string {
	ids := make([]string, 0, len(us))
	for _, u := range us {
		ids = append(ids, cmp.Or(string(u.ID), emailChave(u.Email)))
	}
	slices.Sort(ids)
	return ids
}

// checklistsCanonicos: a ordem de checklists e itens não conta, como a importação só a grava ao criar.
func checklistsCanonicos(cks []clickup.Checklist) []any {
	cks = slices.SortedFunc(slices.Values(cks), func(a, b clickup.Checklist) int { return cmp.Compare(a.ID, b.ID) })
	out := make([]any, 0, len(cks))
	for _, c := range cks {
		itens := []any{}
		for _, i := range slices.SortedFunc(slices.Values(c.Itens), func(a, b clickup.ItemChecklist) int { return cmp.Compare(a.ID, b.ID) }) {
			itens = append(itens, []any{i.ID, i.Nome, i.Feito, strings.Join(idsDasPessoas(responsaveisDoItem(i)), " "), i.Pai})
		}
		out = append(out, []any{c.ID, c.Nome, itens})
	}
	return out
}

// camposCanonicos são os campos preenchidos que a importação lê. A fórmula fica de fora: o ClickUp a recalcula sem
// ninguém mexer na tarefa.
func camposCanonicos(cs []clickup.Campo) []any {
	cs = slices.SortedFunc(slices.Values(cs), func(a, b clickup.Campo) int { return cmp.Compare(a.ID, b.ID) })
	out := []any{}
	for _, c := range cs {
		if _, ok := conversoresClickUp[c.Tipo]; !ok || c.Tipo == "formula" || ehNulo(c.Valor) {
			continue
		}
		if v, _ := json.Marshal(valorCanonico(c)); resumoDe(v) != "" {
			out = append(out, []any{c.ID, json.RawMessage(v)})
		}
	}
	return out
}

// valorCanonico deixa só o que é da tarefa: o valor de relação, pessoas e arquivos traz também o nome, o status e a cor
// do que ele cita, que mudam sozinhos.
func valorCanonico(c clickup.Campo) any {
	switch c.Tipo {
	case "tasks", "users", "attachment":
		return slices.Sorted(slices.Values(citadosNoValor(c.Valor)))
	case "labels":
		var ids []string
		if json.Unmarshal(c.Valor, &ids) == nil {
			slices.Sort(ids)
			return ids
		}
	case "drop_down":
		if f, ok := numeroDe(c.Valor); ok {
			for _, o := range c.Config.Opcoes {
				if float64(o.Ordem) == f {
					return o.ID
				}
			}
		}
	case "checkbox", "manual_progress", "location":
		if v, ok := conversoresClickUp[c.Tipo](c, idsImportados{}); ok {
			return v
		}
	default:
		if v, ok := textoImportado(c, idsImportados{}); ok {
			return v
		}
	}
	var compacto bytes.Buffer
	if json.Compact(&compacto, c.Valor) != nil {
		return nil
	}
	return json.RawMessage(compacto.Bytes())
}

// citadosNoValor são os ids de um valor [{id}].
func citadosNoValor(bruto []byte) []string {
	var refs []struct {
		ID clickup.ID `json:"id"`
	}
	if json.Unmarshal(bruto, &refs) != nil {
		return nil
	}
	ids := make([]string, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, string(r.ID))
	}
	return ids
}
