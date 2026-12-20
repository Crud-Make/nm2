package painel

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const instrucoesBomDia = `Você é o Caco e escreve o "Bom dia" do gestor de um escritório de advocacia.
Recebe as situações que pedem atenção hoje, com os números já calculados. Use só esses números, exatamente como vieram;
não escreva nenhum outro número (nem datas, nem horas, nem porcentagens que não estejam na lista). Português do Brasil, direto.
Responda só com JSON: {"texto":"...","prioridades":[{"texto":"...","situacao":"<tipo>"}]}
- texto: 1 a 3 frases dizendo quantas situações há e qual é a mais grave; sem saudação.
- prioridades: até 5 ações concretas para o gestor aprovar, a mais urgente primeiro, cada uma ligada ao tipo da situação.
Você só sugere: não diga que fez nada.`

var reNumero = regexp.MustCompile(`\d+(?:[.,]\d+)*`)

// nomeSituacao é como cada situação vai ao modelo e ao texto padrão.
var nomeSituacao = map[string]string{
	ValorEmAtraso:        "honorários em atraso",
	ProcessosRevisao:     "processos para revisão prioritária",
	ContratosSemResp:     "contratos fechados sem responsável",
	OportunidadesParadas: "oportunidades sem acompanhamento",
	ConversaoComercial:   "conversão comercial da semana",
}

// escrever pede o texto e as prioridades ao modelo; texto com número que não veio do SQL cai no padrão.
func (c *Caco) escrever(ctx context.Context, tenant pgtype.UUID, s []SituacaoBomDia) (string, []PrioridadeBomDia) {
	quem := sessao.Identidade{TenantID: tenant}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoResumo)
	defer cancelar()
	r, err := c.Modelo.Conversar(ctxIA, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesBomDia, MaxTokens: maxTokensDia,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: listaDeSituacoes(s)}}})
	c.Somar(context.WithoutCancel(ctx), quem, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "painel: bom dia", "tenant_id", tenant.String(), "entrada", r.Uso.Entrada,
		"saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "painel: bom dia sem texto da IA", "tenant_id", tenant.String(), "erro", err)
		return textoPadrao(s), prioridadesPadrao(s)
	}
	texto, prio, ok := lerResposta(r.Texto, s)
	if !ok {
		slog.WarnContext(ctx, "painel: bom dia com resposta da IA fora da regra; vai o padrão", "tenant_id", tenant.String())
		return textoPadrao(s), prioridadesPadrao(s)
	}
	return texto, prio
}

func listaDeSituacoes(s []SituacaoBomDia) string {
	var b strings.Builder
	for _, x := range s {
		fmt.Fprintf(&b, "- %s (%s): %s\n", nomeSituacao[x.Tipo], x.Tipo, frase(x))
	}
	return b.String()
}

// frase é o número da situação escrito como o texto padrão e o modelo devem usar.
func frase(x SituacaoBomDia) string {
	switch {
	case x.Tipo == ValorEmAtraso && x.ValorCentavos != nil:
		return fmt.Sprintf("%d parcelas, %s", x.Quantidade, reais(*x.ValorCentavos))
	case x.Tipo == ConversaoComercial && x.Variacao != nil:
		if *x.Variacao < 0 {
			return fmt.Sprintf("caiu %d pontos percentuais contra a semana anterior", -*x.Variacao)
		}
		return fmt.Sprintf("subiu %d pontos percentuais contra a semana anterior", *x.Variacao)
	}
	return strconv.Itoa(x.Quantidade)
}

// lerResposta aceita só JSON válido cujo texto e prioridades tragam apenas números da lista.
func lerResposta(bruto string, s []SituacaoBomDia) (string, []PrioridadeBomDia, bool) {
	bruto = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(bruto), "```json"), "```"))
	var r struct {
		Texto       string `json:"texto"`
		Prioridades []struct {
			Texto    string `json:"texto"`
			Situacao string `json:"situacao"`
		} `json:"prioridades"`
	}
	if json.Unmarshal([]byte(bruto), &r) != nil || strings.TrimSpace(r.Texto) == "" || !numerosBatem(r.Texto, s) {
		return "", nil, false
	}
	prio := []PrioridadeBomDia{}
	for _, p := range r.Prioridades {
		t := strings.TrimSpace(p.Texto)
		if len(prio) == maxPrioridades || t == "" || len([]rune(t)) > maxTextoPrioridade {
			continue
		}
		if !numerosBatem(t, s) {
			return "", nil, false
		}
		if _, ok := nomeSituacao[p.Situacao]; !ok {
			p.Situacao = ""
		}
		prio = append(prio, PrioridadeBomDia{Ordem: len(prio) + 1, Texto: t, Situacao: p.Situacao})
	}
	return strings.TrimSpace(r.Texto), prio, true
}

// numerosBatem: todo número do texto é uma quantidade, a variação ou o valor (em reais ou centavos) das situações.
func numerosBatem(texto string, s []SituacaoBomDia) bool {
	permitidos := map[string]bool{}
	for _, x := range s {
		permitidos[strconv.Itoa(x.Quantidade)] = true
		if x.Variacao != nil {
			permitidos[strconv.Itoa(max(*x.Variacao, -*x.Variacao))] = true
		}
		if x.ValorCentavos != nil {
			permitidos[strconv.FormatInt(*x.ValorCentavos, 10)] = true
			if *x.ValorCentavos%100 == 0 {
				permitidos[strconv.FormatInt(*x.ValorCentavos/100, 10)] = true
			}
		}
	}
	for _, n := range reNumero.FindAllString(texto, -1) {
		if !permitidos[strings.NewReplacer(".", "", ",", "").Replace(n)] {
			return false
		}
	}
	return true
}

func textoPadrao(s []SituacaoBomDia) string {
	if len(s) == 1 {
		return "Identifiquei 1 situação que precisa da sua atenção hoje: " + nomeSituacao[s[0].Tipo] + "."
	}
	return fmt.Sprintf("Identifiquei %d situações que precisam da sua atenção hoje. A mais grave: %s.", len(s), nomeSituacao[s[0].Tipo])
}

func prioridadesPadrao(s []SituacaoBomDia) []PrioridadeBomDia {
	acao := map[string]string{
		ValorEmAtraso:        "Cobrar os honorários em atraso",
		ProcessosRevisao:     "Revisar os processos com prazo, movimentação a conferir ou parados",
		ContratosSemResp:     "Definir o advogado responsável nos contratos fechados",
		OportunidadesParadas: "Retomar o contato com as oportunidades paradas",
		ConversaoComercial:   "Conferir o que mudou na conversão comercial da semana",
	}
	out := []PrioridadeBomDia{}
	for _, x := range s {
		out = append(out, PrioridadeBomDia{Ordem: len(out) + 1, Texto: acao[x.Tipo], Situacao: x.Tipo})
	}
	return out
}
