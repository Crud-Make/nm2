package agente

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 047, cenário 9 e "teste que prova": o cliente pede para marcar, o agente gera o link e responde; a reserva
// pelo link deixa a nota interna na conversa.
func TestTurno_GeraLinkDeAgendamentoEAReservaDeixaNota(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaLinkAgendamento, Entrada: json.RawMessage(`{}`)}),
		iateste.Chamadas(enviarTexto("2", "Marque o melhor horário pelo link que te mandei.")),
		iateste.Texto(""),
	)
	ag, err := agenda.New(c.pool, nil, nil, []byte("chave-do-state"))
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(c.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	ag.LigarAgendamento("https://nm.invalid", fila)
	c.exec(t, `INSERT INTO config_agendamento (tenant_id, endereco, nome_escritorio, dias_semana) VALUES ($1, 'Rua A, 1', 'E', '{0,1,2,3,4,5,6}')`, c.tenant)
	c.turno.Agenda = ag

	conv := c.receber(t, "5511900000247", "quero marcar um atendimento")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	token := tokenDoResultado(t, c.modelo.Pedidos())
	if len(c.meta.textos) != 1 {
		t.Fatalf("mensagens enviadas = %v, quero 1", c.meta.textos)
	}
	v, err := ag.VerLink(t.Context(), token)
	if err != nil || len(v.Horarios) == 0 {
		t.Fatalf("VerLink = %+v, %v", v, err)
	}
	if _, err := ag.Reservar(t.Context(), token, v.Horarios[0].Inicio, "presencial"); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM notas_conversa WHERE conversa_id = $1 AND origem = 'agendamento'`, conv); n != 1 {
		t.Errorf("notas do agendamento = %d, quero 1", n)
	}
}

// tokenDoResultado acha a url que a ferramenta devolveu ao modelo.
func tokenDoResultado(t *testing.T, pedidos []ia.Pedido) string {
	t.Helper()
	for _, p := range pedidos {
		for _, m := range p.Mensagens {
			for _, r := range m.Resultados {
				var out struct{ URL string }
				if json.Unmarshal([]byte(r.Conteudo), &out) == nil && strings.Contains(out.URL, "/agendar/") {
					return strings.TrimPrefix(out.URL, "https://nm.invalid/agendar/")
				}
			}
		}
	}
	t.Fatal("o modelo não recebeu a url do link")
	return ""
}
