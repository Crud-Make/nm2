package agente

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

const avaliacaoContratar = `{"nota_geral":9.5,"comunicacao":10,"conhecimento_tecnico":9,"postura":10,"adequacao_vaga":9,
"pontos_fortes":["segura"],"pontos_fracos":[],"recomendacao":"contratar","resumo":"Excelente, confiança alta.",
"perguntas_nao_respondidas":[]}`

// Spec 048 parte b, "Agente integrado": o agente pede a avaliação; contratar com confiança alta não muda o status.
func TestTurno_AvaliarEntrevistaNaoDecide(t *testing.T) {
	h := aleatorio(t) + aleatorio(t)
	id := h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaAvaliarEntrevista, Entrada: json.RawMessage(`{"id":"` + id + `"}`)}),
		iateste.Chamadas(enviarTexto("2", "Pedi a avaliação.")),
		iateste.Texto(""),
	)
	var cand, ent pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `WITH ca AS (INSERT INTO candidatos (tenant_id, nome, whatsapp_e164, vaga, status)
		VALUES ($1, 'Bia', '+5575998760000', 'Estágio', 'entrevistado') RETURNING tenant_id, id)
		INSERT INTO entrevistas (id, tenant_id, candidato_id, inicio, fim, link_reuniao, transcricao)
		SELECT $2::uuid, tenant_id, id, now(), now() + interval '1 hour', 'https://meet.example/x', 'Entrevista.' FROM ca
		RETURNING candidato_id, id`, c.tenant, id).Scan(&cand, &ent); err != nil {
		t.Fatal(err)
	}
	cf, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := recrutamento.New(c.pool, cf, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(c.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	rec.LigarFila(fila)
	c.turno.Recrutamento = rec

	conv := c.receber(t, "5511900000349", "avalie a entrevista")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	rec.LigarIA(iateste.Novo(iateste.Texto(avaliacaoContratar)), recrutamento.Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return false },
		Somar:     func(context.Context, pgtype.UUID, float64) {},
	})
	if err := rec.AvaliarEntrevista(t.Context(), c.tenant, ent); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM candidatos c JOIN entrevistas e ON e.candidato_id = c.id
		WHERE c.id = $1 AND c.status = 'entrevistado' AND c.decidido_em IS NULL AND e.situacao_avaliacao = 'pronta'`, cand); n != 1 {
		t.Fatalf("candidato entrevistado com avaliação pronta = %d, quero 1", n)
	}
}
