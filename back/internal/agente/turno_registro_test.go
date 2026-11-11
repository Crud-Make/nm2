package agente

import (
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 024: o turno grava a versão das instruções que leu e as ferramentas que falharam (só nomes conhecidos).
func TestTurno_GravaVersaoEFalhasDasFerramentas(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(
			ia.Chamada{ID: "1", Nome: ferramentaMarcar, Entrada: json.RawMessage(`{}`)},
			ia.Chamada{ID: "2", Nome: "apagar_tudo", Entrada: json.RawMessage(`{}`)},
			enviarTexto("3", "Pode me dizer o melhor horário?"),
		),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900000201", "quero marcar")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	var versao, publicada pgtype.UUID
	var falhas string
	err := c.pool.QueryRow(t.Context(), `SELECT t.versao_id, t.falhas_ferramentas::text, a.versao_publicada_id
		FROM turnos_agente t JOIN agentes a ON a.tenant_id = t.tenant_id AND a.papel = 'atendimento'
		WHERE t.tenant_id = $1 AND t.conversa_id = $2`, c.tenant, conv).Scan(&versao, &falhas, &publicada)
	if err != nil {
		t.Fatal(err)
	}
	if !versao.Valid || versao != publicada {
		t.Errorf("versao_id = %v, quero a publicada %v", versao, publicada)
	}
	if falhas != `["marcar_reuniao"]` {
		t.Errorf("falhas_ferramentas = %s, quero só a conhecida que falhou", falhas)
	}
}
