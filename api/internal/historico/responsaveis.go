package historico

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// O arquivo do ClickUp traz o mesmo responsável em duas grafias: o nome simples ("Fulano Silva") e a menção
// ("[@Fulano Silva](#106183545)", às vezes com espaço antes do "]"). A coluna responsaveis fica como veio; a
// identificação da pessoa é calculada na consulta, só sobre as grafias que a pessoa que consulta vê (spec 094).
//
// Regra: a menção é a pessoa do id (grafias diferentes com o mesmo id são a mesma pessoa). O nome simples se junta
// à menção só quando aquele nome, normalizado, tem exatamente um id entre as menções visíveis; com dois ids ou
// mais não une. Rótulos iguais depois de normalizar ganham sufixo " (1)", " (2)"... nas menções, pela ordem do
// id, e o nome simples fica sem sufixo: o id cru nunca aparece no rótulo.

// identificacao liga cada grafia do arquivo ao rótulo da pessoa e cada rótulo às suas grafias.
type identificacao struct {
	rotulo  map[string]string   // grafia crua -> rótulo
	grafias map[string][]string // rótulo -> grafias cruas, ordenadas
}

// pessoaID é a pessoa em montagem: id da menção ("" no nome simples), nomes vistos e grafias cruas.
type pessoaID struct {
	id      string
	nomes   []string
	grafias []string
}

// lerMencao lê "[@Nome](#id)"; ok falso se não for menção bem formada.
func lerMencao(s string) (nome, id string, ok bool) {
	s = strings.TrimSpace(s)
	corpo, achou := strings.CutPrefix(s, "[@")
	if !achou || !strings.HasSuffix(corpo, ")") {
		return "", "", false
	}
	nome, id, achou = strings.Cut(strings.TrimSuffix(corpo, ")"), "](#")
	nome = strings.TrimSpace(nome)
	if !achou || nome == "" || id == "" || strings.ContainsAny(id, "()[]# ") {
		return "", "", false
	}
	return nome, id, true
}

// normalizarNome é a normalização dos filtros com os espaços de dentro colapsados.
func normalizarNome(s string) string {
	return strings.Join(strings.Fields(normalizarFiltro(s)), " ")
}

// identificar monta as pessoas a partir das grafias visíveis (repetidas ou não).
func identificar(grafias []string) identificacao {
	pessoas, nomeIDs := map[string]*pessoaID{}, map[string][]string{}
	simples := []string{}
	for _, g := range ordenados(grafias) {
		nome, id, ok := lerMencao(g)
		if !ok {
			simples = append(simples, g)
			continue
		}
		if pessoas["#"+id] == nil {
			pessoas["#"+id] = &pessoaID{id: id}
		}
		p := pessoas["#"+id]
		p.nomes, p.grafias = append(p.nomes, nome), append(p.grafias, g)
		if n := normalizarNome(nome); !slices.Contains(nomeIDs[n], id) {
			nomeIDs[n] = append(nomeIDs[n], id)
		}
	}
	for _, g := range simples {
		chave := "n:" + normalizarNome(g)
		if ids := nomeIDs[normalizarNome(g)]; len(ids) == 1 {
			chave = "#" + ids[0]
		}
		if pessoas[chave] == nil {
			pessoas[chave] = &pessoaID{}
		}
		pessoas[chave].nomes = append(pessoas[chave].nomes, strings.TrimSpace(g))
		pessoas[chave].grafias = append(pessoas[chave].grafias, g)
	}
	return rotular(pessoas)
}

// rotular dá a cada pessoa o menor nome visto (normalizado, depois cru) e desempata rótulos iguais.
func rotular(pessoas map[string]*pessoaID) identificacao {
	porBase := map[string][]*pessoaID{}
	base := map[*pessoaID]string{}
	for _, p := range pessoas {
		slices.SortFunc(p.nomes, compararNomes)
		base[p] = p.nomes[0]
		porBase[normalizarNome(p.nomes[0])] = append(porBase[normalizarNome(p.nomes[0])], p)
	}
	idt := identificacao{rotulo: map[string]string{}, grafias: map[string][]string{}}
	for _, grupo := range porBase {
		slices.SortFunc(grupo, compararPessoas)
		k := 0
		for _, p := range grupo {
			r := base[p]
			if len(grupo) > 1 && p.id != "" {
				k++
				r = fmt.Sprintf("%s (%d)", r, k)
			}
			for _, g := range p.grafias {
				idt.rotulo[g] = r
			}
			idt.grafias[r] = ordenados(append(idt.grafias[r], p.grafias...))
		}
	}
	return idt
}

// compararNomes ordena pelo nome normalizado e, no empate, pelo texto como veio.
func compararNomes(a, b string) int {
	return cmp.Or(cmp.Compare(normalizarNome(a), normalizarNome(b)), cmp.Compare(a, b))
}

// compararPessoas põe o nome simples primeiro e as menções pelo id (mais curto antes, depois o texto).
func compararPessoas(a, b *pessoaID) int {
	return cmp.Or(cmp.Compare(len(a.id), len(b.id)), cmp.Compare(a.id, b.id))
}

// rotulos são os rótulos das pessoas, ordenados.
func (idt identificacao) rotulos() []string {
	r := make([]string, 0, len(idt.grafias))
	for k := range idt.grafias {
		r = append(r, k)
	}
	slices.Sort(r)
	return r
}

// rotulosDe são os rótulos distintos de uma tarefa: duas grafias da mesma pessoa contam uma vez.
func (idt identificacao) rotulosDe(responsaveis []string) []string {
	var r []string
	for _, g := range responsaveis {
		if rot, ok := idt.rotulo[g]; ok {
			r = append(r, rot)
		} else {
			r = append(r, g)
		}
	}
	return ordenados(r)
}

// resolver troca cada nome pedido (simples, menção ou rótulo) por todas as grafias da pessoa; sem pessoa visível
// que case é ErrFiltroAmbiguo com candidatos só do que a pessoa vê.
func (idt identificacao) resolver(pedidos []string) ([]string, error) {
	var exatos []string
	for _, p := range pedidos {
		achados := idt.achar(p)
		if len(achados) == 0 {
			termo := normalizarNome(p)
			if nome, _, ok := lerMencao(p); ok {
				termo = normalizarNome(nome)
			}
			return nil, ErrFiltroAmbiguo{Campo: "responsaveis", Candidatos: candidatos(termo, idt.rotulos())}
		}
		for _, r := range achados {
			exatos = append(exatos, idt.grafias[r]...)
		}
	}
	return ordenados(exatos), nil
}

// achar devolve os rótulos das pessoas que casam com o pedido: menção pelo id, senão nome ou rótulo normalizado.
func (idt identificacao) achar(pedido string) []string {
	_, idPedido, mencao := lerMencao(pedido)
	n := normalizarNome(pedido)
	var achados []string
	for g, r := range idt.rotulo {
		_, id, ok := lerMencao(g)
		casa := mencao && ok && id == idPedido
		casa = casa || (!mencao && (normalizarNome(r) == n || (!ok && normalizarNome(g) == n)))
		if casa && !slices.Contains(achados, r) {
			achados = append(achados, r)
		}
	}
	return achados
}

// pares são as grafias e os rótulos em listas paralelas, na ordem das grafias, para a query de agrupamento.
func (idt identificacao) pares() (grafias, pessoas []string) {
	grafias, pessoas = []string{}, []string{}
	for _, r := range idt.rotulos() {
		for _, g := range idt.grafias[r] {
			grafias, pessoas = append(grafias, g), append(pessoas, r)
		}
	}
	return grafias, pessoas
}
