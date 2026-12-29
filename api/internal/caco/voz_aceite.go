package caco

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// O modelo chama confirmar_acao antes de a transcrição do "sim" chegar do navegador: a leitura espera até 3 s por ela.
const (
	leiturasDaFala = 12
	esperaDaFala   = 250 * time.Millisecond
)

const naoOuviOSim = "Não ouvi o sim da pessoa depois da leitura do resumo; nada foi gravado. Leia o resumo inteiro em voz alta, " +
	"pergunte de novo se confirma e só chame confirmar_acao depois da resposta. Se ela disse não ou mudou algo, não confirme."

// ouviuOSim procura o aceite nas falas gravadas da ligação depois da proposta (spec 113, item 5): quem prova é a pessoa,
// não o modelo.
func (v VozAoVivo) ouviuOSim(ctx context.Context, quem sessao.Identidade, p *proposta) (bool, error) {
	conversa, err := v.Conversa(ctx, quem)
	if err != nil {
		return false, fmt.Errorf("conversa do agente para o aceite: %w", err)
	}
	for range leiturasDaFala {
		falas, err := v.Falas(ctx, quem, conversa, p.expira.Add(-TTLProposta))
		if err != nil {
			return false, fmt.Errorf("falas depois da proposta: %w", err)
		}
		if aceitou(falas, p.resumo) {
			return true, nil
		}
		select {
		case <-ctx.Done():
			return false, nil
		case <-time.After(esperaDaFala):
		}
	}
	return false, nil
}

// aceitou exige, nesta ordem, a leitura do resumo pelo Caco e o sim da pessoa como última fala dela. Vale só o que veio
// depois da última fala dela que não é sim: "não" seguido de "certo" não aceita.
func aceitou(falas []fala.FalaDaSessao, resumo string) bool {
	disse, lido := false, ""
	for _, f := range slices.Backward(falas) {
		if f.DoModelo {
			if disse {
				lido += " " + f.Texto
			}
			continue
		}
		if !ehAceite(f.Texto) {
			break
		}
		disse = true
	}
	return disse && leuOResumo(lido, resumo)
}

// leuOResumo separa a leitura de um "deixa eu ver aqui": metade das palavras do resumo, porque o Caco muda uma ou outra e
// diz data e número por extenso.
func leuOResumo(lido, resumo string) bool {
	ditas, total, lidas := palavras(lido), 0, 0
	for _, p := range palavras(resumo) {
		if len(p) < 4 || unicode.IsDigit(rune(p[0])) {
			continue
		}
		total++
		if slices.Contains(ditas, p) {
			lidas++
		}
	}
	return lidas > 0 && lidas*2 >= total
}

// aceite é a fala inteira feita só de sim e de palavras que não mudam o pedido; qualquer outra palavra é dúvida, e dúvida
// não grava.
var aceite = func() *regexp.Regexp {
	const (
		sim = `sim|pode|confirmo|confirma|confirmado|isso|certo|certinho|ok|okay|claro|perfeito|exato|exatamente|correto|beleza|joia|massa|fechado|combinado|bora|aham|uhum|quero|positivo|aceito|autorizo|` +
			`(?:es)?ta (?:bom|certo|otimo|ok)|tudo (?:bem|certo)|manda (?:ver|bala)|vai em frente|com certeza|de acordo`
		apoio = `eu|e|ta|entao|mesmo|ai|que|ser|caco|por favor|obrigad[oa]|valeu|faz|fazer|criar|lancar|registrar|gravar|salvar|marcar|anotar|confirmar|pedir|mandar|seguir|` +
			`[ao] (?:tarefa|prazo|pendencia|minuta)`
	)
	return regexp.MustCompile(`^(?:(?:` + apoio + `) )*(?:` + sim + `)(?: (?:` + sim + `|` + apoio + `))*$`)
}()

func ehAceite(texto string) bool {
	return !strings.Contains(texto, "?") && aceite.MatchString(strings.Join(palavras(texto), " "))
}

// palavras separa o texto em palavras e números, em minúscula e sem acento.
func palavras(s string) []string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
