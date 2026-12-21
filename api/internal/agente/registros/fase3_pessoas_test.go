package registros

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Contador independente da regra de responsáveis da spec 094, reescrito a partir do bruto (sem o pacote historico):
// o nome simples e a menção "[@Nome](#id)" da mesma pessoa são um responsável só; nomes iguais com ids diferentes
// não se unem. O admin vê o arquivo todo, então a regra roda sobre todas as grafias.

// f3Mencao lê "[@Nome](#id)", com ou sem espaço antes do "]"; fora desse formato é nome simples.
func f3Mencao(g string) (nome, id string, ok bool) {
	corpo, achou := strings.CutPrefix(strings.TrimSpace(g), "[@")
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

// f3NormNome: minúsculo, sem acento, sem espaço nas pontas e com os de dentro colapsados.
func f3NormNome(s string) string { return strings.Join(strings.Fields(f3Norm(s)), " ") }

type f3Pessoa struct {
	id    string // "" no nome simples que ficou pessoa própria
	nomes []string
}

// f3ChavesDePessoa liga cada grafia à chave da pessoa: "#id" na menção e no nome simples cujo nome normalizado
// tem exatamente um id entre as menções; senão "n:" + nome normalizado.
func f3ChavesDePessoa(grafias []string) (map[string]string, map[string]*f3Pessoa) {
	idsDoNome := map[string][]string{}
	for _, g := range grafias {
		if nome, id, ok := f3Mencao(g); ok && !slices.Contains(idsDoNome[f3NormNome(nome)], id) {
			idsDoNome[f3NormNome(nome)] = append(idsDoNome[f3NormNome(nome)], id)
		}
	}
	chave, pessoas := map[string]string{}, map[string]*f3Pessoa{}
	for _, g := range grafias {
		nome, id, ok := f3Mencao(g)
		k := "#" + id
		if !ok {
			nome, id, k = strings.TrimSpace(g), "", "n:"+f3NormNome(g)
			if ids := idsDoNome[f3NormNome(g)]; len(ids) == 1 {
				id, k = ids[0], "#"+ids[0]
			}
		}
		if pessoas[k] == nil {
			pessoas[k] = &f3Pessoa{id: id}
		}
		pessoas[k].nomes = append(pessoas[k].nomes, nome)
		chave[g] = k
	}
	return chave, pessoas
}

// f3RotulosDePessoa: o menor nome visto (normalizado, depois cru); rótulos iguais depois de normalizar ganham
// " (1)", " (2)"... nas menções, pela ordem do id (mais curto antes, depois o texto), e o nome simples fica sem sufixo.
func f3RotulosDePessoa(pessoas map[string]*f3Pessoa) map[string]string {
	menor := func(p *f3Pessoa) string {
		return slices.MinFunc(p.nomes, func(a, b string) int { return cmp.Or(cmp.Compare(f3NormNome(a), f3NormNome(b)), cmp.Compare(a, b)) })
	}
	grupos := map[string][]string{}
	for k, p := range pessoas {
		grupos[f3NormNome(menor(p))] = append(grupos[f3NormNome(menor(p))], k)
	}
	rot := map[string]string{}
	for _, ks := range grupos {
		slices.SortFunc(ks, func(a, b string) int {
			x, y := pessoas[a].id, pessoas[b].id
			return cmp.Or(cmp.Compare(len(x), len(y)), cmp.Compare(x, y))
		})
		n := 0
		for _, k := range ks {
			rot[k] = menor(pessoas[k])
			if len(ks) > 1 && pessoas[k].id != "" {
				n++
				rot[k] = fmt.Sprintf("%s (%d)", rot[k], n)
			}
		}
	}
	return rot
}

// f3IdentificarPessoas troca, em cada registro, as grafias pelos rótulos das pessoas, uma vez por pessoa.
func f3IdentificarPessoas(regs []f3Linha) {
	var grafias []string
	for _, r := range regs {
		grafias = append(grafias, r.responsaveis...)
	}
	chave, pessoas := f3ChavesDePessoa(grafias)
	rot := f3RotulosDePessoa(pessoas)
	for i := range regs {
		var out []string
		for _, g := range regs[i].responsaveis {
			if r := rot[chave[g]]; !slices.Contains(out, r) {
				out = append(out, r)
			}
		}
		regs[i].responsaveis = out
	}
}
