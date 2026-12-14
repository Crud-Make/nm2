package agente

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// O histórico vai até 8000 tokens (cenário 7); 4 caracteres por token é a conta de bolso do provedor.
const (
	tetoTokensHistorico = 8000
	caracteresPorToken  = 4
	fusoDoEscritorio    = "America/Sao_Paulo"
)

var diasDaSemana = [...]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}

// pedido monta a chamada (regras, identidade do escritório e instruções do papel): instruções estáveis (com cache) e o contexto do turno depois, com a hora no fim.
// Com material, a regra de usá-lo e a ferramenta de consulta entram no turno; no de um criado, a regra e a ferramenta de trocar.
func (t *Turno) pedido(e *execucao, material bool, identidade string) ia.Pedido {
	regras, fs := InstrucoesPlataforma, ferramentas
	if material {
		regras, fs = regras+instrucoesMaterial, append(slices.Clone(ferramentas), consultarConhecimento)
	}
	if t.Legislacao != nil {
		regras, fs = regras+instrucoesLegislacao, append(slices.Clone(fs), buscarLegislacao)
	}
	if e.agente.Valid {
		regras, fs = regras+instrucoesCriado, append(slices.Clone(fs), trocarDeAgente)
	}
	return ia.Pedido{
		Modelo:      ia.ModeloConversa,
		Estavel:     comIdentidade(regras, identidade, e.papel.Instrucoes),
		Volatil:     volatil(e.c, t.agora()) + blocoDoRetorno(e, t.agora()) + blocoDaConsulta(e) + blocoDaResposta(e) + e.playbook,
		Mensagens:   historico(e.c.Mensagens),
		Ferramentas: fs,
		MaxTokens:   maxTokensResposta,
	}
}

// volatil é o que muda a cada turno: ficha, resumo, compromissos, notas e a hora no fuso do escritório.
func volatil(c conversa.Contexto, agora time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Conversa\nCanal: %s\n", c.Canal)
	if c.ContatoNome != "" {
		fmt.Fprintf(&b, "Nome do cliente: %s\n", c.ContatoNome)
	}
	if c.Resumo != "" {
		fmt.Fprintf(&b, "\n## Resumo da conversa\n%s\n", c.Resumo)
	}
	lista(&b, "Compromissos", c.Compromissos)
	lista(&b, "Notas internas da equipe (não mostre ao cliente)", c.Notas)
	fmt.Fprintf(&b, "\n## Agora\n%s\n", hora(agora))
	return b.String()
}

func lista(b *strings.Builder, titulo string, itens []string) {
	if len(itens) == 0 {
		return
	}
	fmt.Fprintf(b, "\n## %s\n", titulo)
	for _, i := range itens {
		fmt.Fprintf(b, "- %s\n", i)
	}
}

func hora(agora time.Time) string {
	if fuso, err := time.LoadLocation(fusoDoEscritorio); err == nil {
		agora = agora.In(fuso)
	}
	return diasDaSemana[agora.Weekday()] + ", " + agora.Format("02/01/2006 15:04") + " (horário de Brasília)"
}

// historico corta as mais antigas até caber no teto, junta as vizinhas do mesmo lado e começa pelo cliente,
// como o provedor exige.
func historico(ms []conversa.MensagemDoContexto) []ia.Mensagem {
	inicio, total := len(ms), 0
	for inicio > 0 {
		total += utf8.RuneCountInString(ms[inicio-1].Texto)/caracteresPorToken + 1
		if total > tetoTokensHistorico {
			break
		}
		inicio--
	}
	var out []ia.Mensagem
	for _, m := range ms[inicio:] {
		papel := ia.PapelUsuario
		if m.Direcao != "entrada" {
			papel = ia.PapelAssistente
		}
		switch {
		case len(out) == 0 && papel == ia.PapelAssistente:
			continue
		case len(out) > 0 && out[len(out)-1].Papel == papel:
			out[len(out)-1].Texto += "\n" + m.Texto
		default:
			out = append(out, ia.Mensagem{Papel: papel, Texto: m.Texto})
		}
	}
	return out
}
