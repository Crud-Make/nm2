package equipe

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/nome"
)

// LeituraComum é uma leitura do escritório oferecida também fora da área dona dela (spec 117, item 3): só lê, com a identidade de quem
// pergunta.
type LeituraComum struct {
	Ferramenta ia.Ferramenta
	Ler        func(ctx context.Context, c ia.Chamada, p Pedido) Lida
}

// Lida é o que a leitura devolveu: Achou é que veio dado ou uma recusa que a pessoa precisa ouvir; NaoLeu é que ela falhou, e dizer que
// não há nada seria falso.
type Lida struct {
	ia.Resultado
	Achou, NaoLeu bool
}

// instrucoesDasLeituras vão junto só quando alguma leitura comum é oferecida.
const instrucoesDasLeituras = `

## Leituras do escritório inteiro
As outras ferramentas e os trechos já achados cobrem só uma parte do escritório: o vazio deles não é resposta. Isto vale sobre as
instruções acima: só diga que não encontrou ou não sabe algo do escritório depois de fazer a leitura que cobre o assunto.
- ver_operacao: no assunto responsavel, a tarefa aberta ou já concluída e quem responde ou fez; em documentos, o que ainda falta, também
  os passos por fazer de uma tarefa; e ainda prazo e audiência. A agenda de alguém ou da
  equipe é ela, assunto prazos com de e ate: reunião é só parte do que há marcado num dia.
- ver_historico_do_cliente: o que envolve um cliente citado pelo nome, mesmo incompleto.
- ver_tarefa_clickup: o que há dentro de uma tarefa ou demanda (subtarefas, checklist, comentários, anexos, quem fez cada coisa). O ID
  você acha, não a pessoa: procure a tarefa pelo cliente ou pelo assunto nas duas de cima e use o que vem depois de "aberto=" no link.
  Pergunta sobre o andamento ou a história de uma demanda só se responde com ela aberta: a lista das de cima traz só parte.
O termo da procura é só o que distingue o assunto, em uma ou duas palavras, e o nome de uma pessoa vai inteiro, como foi dito. Voltou
vazio e o termo tinha palavra do assunto, tente mais uma vez com menos delas ou só com o nome do cliente. O nome inteiro que voltou vazio
não está ali: não o procure pela metade, que traz outra pessoa. Já com a resposta, não leia mais.`

// avisoMaisLarga vai depois do <conteudo>, onde ordem não vale, e diz só as palavras que o modelo tirou da própria busca: sem elas ele
// não sabe se cortou o nome ou o assunto. Nada do que a busca trouxe entra aqui.
const avisoMaisLarga = "\n\nAtenção: esta busca é outra que você já fez nesta pergunta, sem: %s. Se isso é parte do nome da pessoa procurada e a busca " +
	"com o nome inteiro não a achou, o que veio aqui é de OUTRA pessoa: comece dizendo que não achou o nome pedido e, no máximo, pergunte se é a " +
	"pessoa parecida, só com o nome dela: quem cuida, situação, datas e tudo o mais que veio dela ficam fora da resposta. Se isso é do assunto, e " +
	"não do nome, o nome continua inteiro: o resultado vale, responda com ele sem perguntar se é a pessoa."

// campoDoNome é onde vai o nome procurado em cada leitura do escritório inteiro.
var campoDoNome = map[string]string{"ver_operacao": "termo", "ver_historico_do_cliente": "cliente"}

// procurados são os nomes já procurados numa pergunta; as chamadas de um passo podem rodar juntas.
type procurados struct {
	mu    sync.Mutex
	nomes []string
}

// tiradas guarda o nome que a chamada procura e diz que palavras faltam nele quando é só parte de outro já procurado. Se só saiu o assunto
// ("laudo Ana Lima" e depois "Ana Lima"), o nome está inteiro e nada falta: com o aviso, o modelo estranhava o próprio nome pedido.
func (ps *procurados) tiradas(c ia.Chamada) (fora []string) {
	var entrada map[string]any
	_ = json.Unmarshal(c.Entrada, &entrada) // entrada inválida é a leitura que recusa
	novo, _ := entrada[campoDoNome[c.Nome]].(string)
	ps.mu.Lock()
	defer ps.mu.Unlock()
	for _, antes := range ps.nomes {
		if saiu := nome.Ler(antes).Fora(novo); nome.Ler(novo).Igual(antes) && !soAssunto(antes, saiu) {
			fora = append(fora, saiu...)
		}
	}
	ps.nomes = append(ps.nomes, novo)
	slices.Sort(fora)
	return slices.Compact(fora)
}

// soAssunto diz se, no termo como o modelo o escreveu, saíram só as palavras em minúscula da frente e ficou só nome próprio. Na dúvida (tudo
// em minúscula, "Ana lima" e depois "Ana") é não: o aviso a mais só pergunta, o que falta deixa passar outra pessoa.
func soAssunto(termo string, saiu []string) bool {
	ps, maiuscula := nome.Ler(termo).Fora(""), func(p string) bool {
		inicial, _ := utf8.DecodeRuneInString(p)
		return unicode.IsUpper(inicial)
	}
	ficou := ps[len(saiu):]
	return slices.Equal(ps[:len(saiu)], saiu) && !slices.ContainsFunc(saiu, maiuscula) &&
		!slices.ContainsFunc(ficou, func(p string) bool { return !maiuscula(p) })
}

// LeiturasAlem são as leituras comuns que não estão entre as ferramentas dadas: nenhuma vai repetida à área que já a tem.
func (p Pedido) LeiturasAlem(fs []ia.Ferramenta) []LeituraComum {
	return slices.DeleteFunc(slices.Clone(p.Leituras), func(l LeituraComum) bool {
		_, tem := dada(fs, l.Ferramenta.Nome)
		return tem
	})
}

// ComLeituras acrescenta ao pedido da área as leituras comuns que ela não tem, com a instrução delas, e devolve quem atende todas as
// chamadas. Elas entram nas ferramentas do pedido: o portão de nível e o registro do que foi usado valem como nas da área. A busca que
// ficou mais larga que outra da mesma pergunta volta com o avisoMaisLarga.
func (p Pedido) ComLeituras(ped ia.Pedido, chamar func(context.Context, ia.Chamada) ia.Resultado) (ia.Pedido, func(context.Context, ia.Chamada) ia.Resultado) {
	if len(p.Leituras) == 0 {
		return ped, chamar
	}
	alem := p.LeiturasAlem(ped.Ferramentas)
	ped.Estavel += instrucoesDasLeituras
	ped.Ferramentas = slices.Clone(ped.Ferramentas)
	for _, l := range alem {
		ped.Ferramentas = append(ped.Ferramentas, l.Ferramenta)
	}
	atender := func(ctx context.Context, c ia.Chamada) ia.Resultado {
		for _, l := range alem {
			if l.Ferramenta.Nome == c.Nome {
				return l.Ler(ctx, c, p).Resultado
			}
		}
		return chamar(ctx, c)
	}
	var ps procurados
	return ped, func(ctx context.Context, c ia.Chamada) ia.Resultado {
		tiradas := ps.tiradas(c)
		r := atender(ctx, c)
		if len(tiradas) > 0 && !r.Erro {
			r.Conteudo += fmt.Sprintf(avisoMaisLarga, strings.Join(tiradas, ", "))
		}
		return r
	}
}
