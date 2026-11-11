package orquestrador

import (
	"fmt"
	"time"
	_ "time/tzdata" // DD/MM e HH:MM do escritório não podem depender do fuso do contêiner

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Regras escritas da spec 044; os nomes batem com o enum regra do contrato.
const (
	RegraAudiencia = "audiencia_sem_confirmacao"
	RegraPrazo     = "prazo_vencendo"
)

// Ferramentas que cada regra roda ao aprovar.
const (
	ferramentaAudiencia = "responder_cliente"
	ferramentaPrazo     = "avisar_prazo_vencendo"
)

// Janelas das regras (spec 044, comportamento 2).
const (
	janelaAudiencia  = 15 * 24 * time.Hour
	diasUteisDoPrazo = 5
)

var fusoSP = func() *time.Location {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return fuso
	}
	return time.FixedZone("-03", -3*60*60)
}()

// candidato é o que uma regra propõe para um fato.
type candidato struct {
	Regra      string
	FatoID     pgtype.UUID
	Ferramenta string
	Motivo     string
}

// regraAudiencia (R1): audiência agendada nos próximos 15 dias com o "Cliente ciente" em aberto.
func regraAudiencia(agora time.Time, lista []audiencia.SemCiente) []candidato {
	var out []candidato
	for _, a := range lista {
		if a.DataHora.Before(agora) || a.DataHora.After(agora.Add(janelaAudiencia)) {
			continue
		}
		out = append(out, candidato{Regra: RegraAudiencia, FatoID: a.ID, Ferramenta: ferramentaAudiencia,
			Motivo: fmt.Sprintf("Confirmar a audiência de %s com o cliente", a.DataHora.In(fusoSP).Format("02/01"))})
	}
	return out
}

// regraPrazo (R2): prazo em aberto vencendo de hoje até 5 dias úteis.
func regraPrazo(agora time.Time, lista []processo.PrazoDoCliente) []candidato {
	hoje := processo.HojeSP(agora)
	var out []candidato
	for _, p := range lista {
		if p.DataLimite.Before(hoje) || processo.DiasUteisAte(hoje, p.DataLimite) > diasUteisDoPrazo {
			continue
		}
		out = append(out, candidato{Regra: RegraPrazo, FatoID: p.ID, Ferramenta: ferramentaPrazo,
			Motivo: fmt.Sprintf("Avisar a equipe do prazo de %s do processo %s", p.DataLimite.Format("02/01"), p.NumeroCNJ)})
	}
	return out
}

// perguntaAudiencia é a mensagem fixa que o aprovar da R1 manda ao cliente.
func perguntaAudiencia(dataHora time.Time) string {
	return "Olá! Sua audiência está marcada para " + dataHora.In(fusoSP).Format("02/01 às 15:04") +
		". Você confirma que está ciente? Responda SIM para confirmar."
}
