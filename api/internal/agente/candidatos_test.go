package agente

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// Spec 048 parte a, "Agente integrado": o agente cadastra quem pediu vaga com o telefone da conversa; um número vindo
// do modelo é ignorado (Thiago, 03/11: o Turno fala com cliente).
func TestTurno_CadastraComOTelefoneDaConversa(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaCadastrarCandidato, Entrada: json.RawMessage(
			`{"nome":"Bruna Lima","vaga":"Estágio","whatsapp":"(75) 99876-5432"}`)}),
		iateste.Chamadas(enviarTexto("2", "Cadastro feito, mandei o link.")),
		iateste.Texto(""),
	)
	cf, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	if c.turno.Recrutamento, err = recrutamento.New(c.pool, cf, t.TempDir()); err != nil {
		t.Fatal(err)
	}

	conv := c.receber(t, "5511900000348", "quero me candidatar à vaga de estágio")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM candidatos WHERE tenant_id = $1 AND criado_por IS NULL
		AND whatsapp_e164 = '+5511900000348' AND status = 'registrado'`, c.tenant); n != 1 {
		t.Fatalf("candidatos do agente com o telefone da conversa = %d, quero 1", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM candidatos WHERE tenant_id = $1 AND whatsapp_e164 = '+5575998765432'`, c.tenant); n != 0 {
		t.Fatalf("candidato com o número do modelo = %d, quero 0", n)
	}
	var link bool
	for _, p := range c.modelo.Pedidos() {
		for _, m := range p.Mensagens {
			for _, r := range m.Resultados {
				link = link || strings.Contains(r.Conteudo, `"link":"/interview/`)
			}
		}
	}
	if !link {
		t.Fatal("o link do candidato não voltou ao modelo")
	}
}
