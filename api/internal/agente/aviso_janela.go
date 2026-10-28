package agente

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// O aviso ao cliente sai das 8 h às 20 h de São Paulo, em dia útil (spec 026, cenário 34).
const (
	avisoAbreAs  = 8
	avisoFechaAs = 20
)

// variaveisDoTemplate: o template de movimentação leva o número final e o resumo ao cliente, nessa ordem.
const variaveisDoTemplate = 2

// TemplateDoAviso acha o template aprovado de movimentação do escritório (spec 009); false quando não há.
type TemplateDoAviso func(ctx context.Context, tenant pgtype.UUID) (conversa.Modelo, bool, error)

// esperaDoHorario é quanto falta para a próxima abertura; 0 dentro do horário em dia útil.
func esperaDoHorario(agora time.Time) time.Duration {
	local := agora.In(fusoDoMes)
	hoje := processo.HojeSP(agora)
	if diaUtil(hoje) && local.Hour() >= avisoAbreAs && local.Hour() < avisoFechaAs {
		return 0
	}
	dia := hoje
	if !diaUtil(hoje) || local.Hour() >= avisoFechaAs {
		dia = processo.DataLimite(hoje, 1, false) // o próximo dia útil, pela mesma conta dos prazos
	}
	abre := time.Date(dia.Year(), dia.Month(), dia.Day(), avisoAbreAs, 0, 0, 0, fusoDoMes)
	return abre.Sub(agora)
}

// diaUtil usa o calendário dos prazos: o dia útil seguinte ao de ontem é hoje só se hoje é útil.
func diaUtil(hoje time.Time) bool {
	ontem := hoje.AddDate(0, 0, -1)
	d := processo.DataLimite(ontem, 1, false)
	return d.Year() == hoje.Year() && d.YearDay() == hoje.YearDay()
}

// mensagemDoAviso é o texto livre (cenário 31); várias do mesmo dia viram uma mensagem (cenário 34).
func mensagemDoAviso(final string, resumos []string, convite string) string {
	var b strings.Builder
	if len(resumos) == 1 {
		b.WriteString("Houve uma novidade no seu processo final " + final + ": " + resumos[0])
	} else {
		b.WriteString("Houve novidades no seu processo final " + final + ":")
		for _, r := range resumos {
			b.WriteString("\n- " + r)
		}
	}
	if convite = strings.TrimSpace(convite); convite != "" {
		b.WriteString("\n\n" + convite)
	}
	return b.String()
}

// valoresDoTemplate preenche o número final e os resumos; template com outro formato não serve.
func valoresDoTemplate(m conversa.Modelo, final string, resumos []string) (map[string]string, bool) {
	if m.Situacao != "aprovado" || !m.Suportado || len(m.Variaveis) != variaveisDoTemplate {
		return nil, false
	}
	// Os resumos vão numa linha só: a variável fica dentro de uma frase do template.
	resumo := strings.Join(strings.Fields(strings.Join(resumos, " ")), " ")
	return map[string]string{m.Variaveis[0]: final, m.Variaveis[1]: resumo}, true
}
