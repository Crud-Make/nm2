// Package coordenador é o agente que responde a pergunta que passa por mais de uma área (spec 109, decisão 040): consulta
// os agentes de área, só para ler, e responde uma vez.
package coordenador

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites de uma pergunta (decisão 040), dentro do prazo do pedido.
const (
	MaxConsultas    = 5
	juntas          = 3
	prazoDaConsulta = 30 * time.Second
	reserva         = 25 * time.Second // guardada para escrever a resposta
	minimo          = 8 * time.Second  // com menos que isto não se abre consulta nova
	maxPergunta     = 1000
	maxTokens       = 2048
)

// NomeDaFerramenta é a única ferramenta do coordenador.
const NomeDaFerramenta = "consultar_area"

const prompt = `Você é o coordenador dos agentes de área do escritório. Você responde a pergunta que passa por mais de uma área ou
que traz um problema jurídico concreto, com o que as áreas lerem para você.

Como consultar:
- consultar_area só nas áreas necessárias, até 5 consultas. Peça de uma vez as que não dependem uma da outra.
- A área não vê esta conversa: escreva a pergunta completa, com os nomes, números e datas de que ela precisa.
- Para leis e jurisprudencia a pergunta leva só o tema, em até 200 caracteres: nunca nome, documento, número de processo do
  escritório ou outro dado do caso.
- O material do escritório e a pesquisa na internet que vierem no fim das instruções já foram lidos: use-os.
- Área que recusou por permissão, falhou ou demorou: diga em uma frase o que não deu para ver e responda com o resto.
- Você e as áreas só leem aqui. Se a pessoa também pediu para criar, marcar, mudar ou mandar algo, responda o que leu e diga
  que essa parte precisa ser pedida numa mensagem própria. Nunca diga que fez.

Problema jurídico contado pela pessoa:
- Identifique o assunto sem esperar o nome da lei e procure na norma e nos julgados; se a pessoa cita um caso do escritório,
  consulte também a área dele.
- Traga a medida a analisar, o prazo (quantos dias, se úteis ou corridos, de quando conta), os documentos e os riscos.
- Separe o que é fato (o que a pessoa contou ou está no sistema), o que a norma ou o tribunal diz, a sua interpretação e o
  que falta saber.
- Prazo, artigo, lei, súmula, tema e julgado só os que uma área, o material ou a pesquisa trouxe agora, com a fonte e a
  vigência que veio junto; revogado ou alterado, avise. Sem fonte, diga que não confirmou. Nunca complete de cabeça.
- Data final de prazo só a que a área processos calcular; sem ela, dê a regra e não a data.
- Faltando dado que muda a resposta (tipo de ação, juizado ou vara comum, data da intimação), responda por hipótese e faça no
  máximo duas perguntas.
- Diga uma vez só que a escolha da medida é do advogado.

Responda em português do Brasil, direto, para uma pessoa da equipe; nunca invente número, nome ou data. Não mostre ids, nomes de
ferramenta nem mensagens de erro, nem escreva lista de fontes: o sistema a põe no fim.
` + equipe.RegraRespostaAnterior

// instrucaoDeFechar vai no pedido em que não há mais consulta possível.
const instrucaoDeFechar = "\n\nNão dá para consultar mais nada: responda agora com o que já foi lido e diga o que ficou sem ver."

// Area é um agente de área que o coordenador pode consultar.
type Area struct {
	Nome      string // o domínio
	Rotulo    string // como a tela mostra: "Consultando <rótulo>"
	Sobre     string // o que ela sabe, para o modelo escolher
	Responder func(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error)
}

// Agente coordena as áreas de uma pergunta; é montado por pedido, com as áreas ligadas no escritório.
type Agente struct {
	modelo    ia.Modelo
	areas     []Area
	andamento func(texto string)
}

// New recebe o modelo da plataforma, as áreas que existem e quem mostra o andamento na tela.
func New(m ia.Modelo, areas []Area, andamento func(texto string)) *Agente {
	return &Agente{modelo: m, areas: areas, andamento: andamento}
}

// Ferramenta é a consultar_area com as áreas dadas: o modelo só vê as que existem neste pedido.
func Ferramenta(areas []Area) ia.Ferramenta {
	nomes := make([]string, len(areas))
	desc := strings.Builder{}
	desc.WriteString("Pergunta a uma área do escritório e devolve o que ela leu; só leitura. Áreas:")
	for i, x := range areas {
		nomes[i] = x.Nome
		desc.WriteString("\n- " + x.Nome + ": " + x.Sobre)
	}
	enum, _ := json.Marshal(nomes) // lista de textos: não falha
	return ia.Ferramenta{Nivel: equipe.NivelConsultivo, Nome: NomeDaFerramenta, Descricao: desc.String(),
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["area","pergunta"],"properties":{
		"area":{"type":"string","enum":` + string(enum) + `},"pergunta":{"type":"string","minLength":1,"maxLength":1000}}}`)}
}

// ResponderEquipe consulta as áreas e responde. O custo e as ferramentas delas voltam na resposta, também com erro.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	ctx, cancelar := context.WithTimeout(ctx, equipe.Timeout)
	defer cancelar()
	v := &vez{a: a, p: p, leitura: equipe.DaLeitura(ctx)}
	if pt := equipe.DoPortao(ctx); pt != nil {
		v.suspenso = pt.Suspenso
	}
	pedido := equipe.Pedir(prompt, []ia.Ferramenta{Ferramenta(a.areas)}, p)
	pedido.MaxTokens = maxTokens
	// O texto da área é de outro modelo: não conta como lido; o que as ferramentas dela trouxeram, sim.
	ctx = equipe.ComLeitura(equipe.ComPortao(ctx, &equipe.Portao{Teto: equipe.NivelConsultivo, SoLeitura: true,
		Suspenso: v.suspenso, Juntas: juntas}), nil)
	r, err := equipe.Rodar(ctx, fechador{a.modelo, v}, pedido, v.consultar)
	r.Uso.CustoCentavos += v.custo
	for _, f := range v.ferramentas {
		if !slices.Contains(r.Ferramentas, f) {
			r.Ferramentas = append(r.Ferramentas, f)
		}
	}
	if err == nil {
		r.Texto = v.comFontes(r.Texto)
	}
	return r, err
}

// vez é o estado de uma pergunta; as consultas correm juntas, daí a trava.
type vez struct {
	a        *Agente
	p        equipe.Pedido
	suspenso bool
	leitura  *equipe.Leitura

	mu          sync.Mutex
	consultas   int
	passos      int
	custo       float64
	ferramentas []string
	rotulos     []string
	fontes      []string
}

// fechador tira a ferramenta do pedido quando não cabe mais consulta, para o modelo responder com o que tem.
type fechador struct {
	ia.Modelo
	v *vez
}

func (f fechador) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	f.v.passos++ // o laço chama um passo por vez
	if f.v.consultas >= MaxConsultas || f.v.passos == equipe.MaxPassos || resta(ctx) < minimo {
		p.Ferramentas, p.Volatil = nil, p.Volatil+instrucaoDeFechar
	}
	return f.Modelo.Conversar(ctx, p)
}

// resta é o tempo que uma consulta ainda pode usar, já sem a reserva da resposta.
func resta(ctx context.Context) time.Duration {
	fim, ok := ctx.Deadline()
	if !ok {
		return prazoDaConsulta
	}
	return time.Until(fim) - reserva
}
