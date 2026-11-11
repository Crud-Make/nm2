package orquestrador

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

func id(b byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{b}, Valid: true} }

func TestRegraAudiencia_SoDentroDos15Dias(t *testing.T) {
	agora := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC) // segunda
	lista := []audiencia.SemCiente{
		{ID: id(1), DataHora: agora.Add(3 * 24 * time.Hour)},
		{ID: id(2), DataHora: agora.Add(16 * 24 * time.Hour)},
	}
	got := regraAudiencia(agora, lista)
	if len(got) != 1 || got[0].FatoID != id(1) || got[0].Motivo != "Confirmar a audiência de 05/11 com o cliente" {
		t.Fatalf("regraAudiencia = %+v", got)
	}
}

func TestRegraPrazo_AteCincoDiasUteis(t *testing.T) {
	agora := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC) // segunda; 15/11 é feriado (domingo)
	dia := func(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }
	lista := []processo.PrazoDoCliente{
		{ID: id(1), NumeroCNJ: "0000001-00.2026.8.26.0001", DataLimite: dia(9)},  // 5 úteis
		{ID: id(2), NumeroCNJ: "0000002-00.2026.8.26.0001", DataLimite: dia(10)}, // 6 úteis
		{ID: id(3), NumeroCNJ: "0000003-00.2026.8.26.0001", DataLimite: dia(1)},  // já venceu
	}
	got := regraPrazo(agora, lista)
	if len(got) != 1 || got[0].FatoID != id(1) ||
		got[0].Motivo != "Avisar a equipe do prazo de 09/11 do processo 0000001-00.2026.8.26.0001" {
		t.Fatalf("regraPrazo = %+v", got)
	}
}

func TestPerguntaAudiencia_HoraDeSaoPaulo(t *testing.T) {
	got := perguntaAudiencia(time.Date(2026, 11, 5, 17, 30, 0, 0, time.UTC))
	want := "Olá! Sua audiência está marcada para 05/11 às 14:30. Você confirma que está ciente? Responda SIM para confirmar."
	if got != want {
		t.Fatalf("pergunta = %q", got)
	}
}
