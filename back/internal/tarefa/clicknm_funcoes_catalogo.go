package tarefa

import "slices"

// Funções ligáveis do ClickNM (spec 055-A2, item 2): catálogo fixo, sem tabela; o CHECK da 0147 bate com as chaves.

// Chaves das três funções com efeito no back; as outras são só exibição na tela.
const (
	funcaoAvisoIncompleta      = "aviso_incompleta"
	funcaoAvisoDependencia     = "aviso_dependencia"
	funcaoReagendarDependentes = "reagendar_dependentes"
)

// FuncaoCatalogo é uma função do catálogo: a chave, o nome da tela, o valor sem linha em nó nenhum e de quem depende.
type FuncaoCatalogo struct {
	Chave       string   `json:"chave"`
	Nome        string   `json:"nome"`
	NasceLigada bool     `json:"nasceLigada"`
	DependeDe   []string `json:"dependeDe"`
}

// CatalogoFuncoes é o catálogo na ordem da tela.
var CatalogoFuncoes = []FuncaoCatalogo{
	{Chave: "prioridade", Nome: "Prioridade", NasceLigada: true, DependeDe: []string{}},
	{Chave: "tags", Nome: "Tags", NasceLigada: true, DependeDe: []string{}},
	{Chave: "multiplos_responsaveis", Nome: "Vários responsáveis", NasceLigada: true, DependeDe: []string{}},
	{Chave: "subtarefas_aninhadas", Nome: "Subtarefas aninhadas", NasceLigada: true, DependeDe: []string{}},
	{Chave: "tempo", Nome: "Controle de tempo", NasceLigada: true, DependeDe: []string{}},
	{Chave: "estimativa", Nome: "Estimativa", NasceLigada: true, DependeDe: []string{}},
	{Chave: "pontos_sprint", Nome: "Pontos de sprint", NasceLigada: true, DependeDe: []string{}},
	{Chave: "sprints", Nome: "Sprints", NasceLigada: true, DependeDe: []string{"estimativa"}},
	{Chave: "tempo_em_status", Nome: "Tempo em status", NasceLigada: true, DependeDe: []string{}},
	{Chave: funcaoAvisoIncompleta, Nome: "Aviso de subtarefa incompleta", NasceLigada: true, DependeDe: []string{}},
	{Chave: funcaoAvisoDependencia, Nome: "Aviso de dependência aberta", NasceLigada: true, DependeDe: []string{}},
	{Chave: funcaoReagendarDependentes, Nome: "Reagendar dependentes", NasceLigada: false, DependeDe: []string{}},
}

// funcaoDoCatalogo acha a função pela chave.
func funcaoDoCatalogo(chave string) (FuncaoCatalogo, bool) {
	i := slices.IndexFunc(CatalogoFuncoes, func(f FuncaoCatalogo) bool { return f.Chave == chave })
	if i < 0 {
		return FuncaoCatalogo{}, false
	}
	return CatalogoFuncoes[i], true
}

// FuncaoLigada é o schema FuncaoLigada do contrato.
type FuncaoLigada struct {
	Chave     string   `json:"chave"`
	Nome      string   `json:"nome"`
	Ligada    bool     `json:"ligada"`
	Herdada   bool     `json:"herdada"`
	DependeDe []string `json:"dependeDe"`
}

// resolverFuncoes aplica a herança: niveis[0] são as linhas próprias do nó, depois a do pai e a do avô (lista →
// pasta → espaço); sem linha em nível nenhum, vale o nasceLigada.
func resolverFuncoes(niveis ...map[string]bool) []FuncaoLigada {
	saida := make([]FuncaoLigada, 0, len(CatalogoFuncoes))
	for _, f := range CatalogoFuncoes {
		r := FuncaoLigada{Chave: f.Chave, Nome: f.Nome, Ligada: f.NasceLigada, Herdada: true, DependeDe: f.DependeDe}
		for i, n := range niveis {
			if v, ok := n[f.Chave]; ok {
				r.Ligada, r.Herdada = v, i > 0
				break
			}
		}
		saida = append(saida, r)
	}
	return saida
}

// estadoDe é chave → ligada.
func estadoDe(fs []FuncaoLigada) map[string]bool {
	m := make(map[string]bool, len(fs))
	for _, f := range fs {
		m[f.Chave] = f.Ligada
	}
	return m
}

// cascatear aplica o pedido ao estado atual e resolve a dependência declarada: ligar liga do que depende; no fim,
// quem depende de uma desligada desliga (isso também decide o pedido contraditório). Devolve o estado final e as
// chaves que mudaram sem estar no pedido (ligouTambem, desligouTambem), na ordem do catálogo.
func cascatear(atual, pedido map[string]bool) (final map[string]bool, ligou, desligou []string) {
	final = make(map[string]bool, len(atual))
	for k, v := range atual {
		final[k] = v
	}
	for k, v := range pedido {
		final[k] = v
	}
	for k, v := range pedido {
		if v {
			ligarDependencias(final, pedido, k)
		}
	}
	desligarDependentes(final)
	for _, f := range CatalogoFuncoes {
		p, noPedido := pedido[f.Chave]
		switch {
		case final[f.Chave] && !atual[f.Chave] && !noPedido:
			ligou = append(ligou, f.Chave)
		case !final[f.Chave] && (atual[f.Chave] || p) && (!noPedido || p):
			desligou = append(desligou, f.Chave)
		}
	}
	return final, ligou, desligou
}

// desligarDependentes desliga, até estabilizar, quem depende de uma desligada.
func desligarDependentes(final map[string]bool) {
	for mudou := true; mudou; {
		mudou = false
		for _, f := range CatalogoFuncoes {
			if final[f.Chave] && slices.ContainsFunc(f.DependeDe, func(d string) bool { return !final[d] }) {
				final[f.Chave], mudou = false, true
			}
		}
	}
}

// ligarDependencias liga, em profundidade, aquilo de que a chave depende, menos o que o pedido desliga.
func ligarDependencias(final, pedido map[string]bool, chave string) {
	f, _ := funcaoDoCatalogo(chave)
	for _, d := range f.DependeDe {
		if v, ok := pedido[d]; (ok && !v) || final[d] {
			continue
		}
		final[d] = true
		ligarDependencias(final, pedido, d)
	}
}
