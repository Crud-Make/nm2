package agente

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// conviteFalso é a Meta na fronteira do convite: só aceita template e guarda o que mandaria.
type conviteFalso struct{ enviados []recrutamento.EnvioConvite }

func (*conviteFalso) ConferirTemplate(context.Context, pgtype.UUID, string) error { return nil }

func (f *conviteFalso) EnviarConvite(_ context.Context, e recrutamento.EnvioConvite) (string, error) {
	f.enviados = append(f.enviados, e)
	return "wamid.convite", nil
}

type identidadeFixa sessao.Identidade

func (i identidadeFixa) Validar(context.Context, []byte) (sessao.Identidade, error) {
	return sessao.Identidade(i), nil
}

// Spec 048 parte c, "Agente integrado": o agente agenda e convida; o convite sai como template e a decisão não é dele.
func TestTurno_AgendaEConvidaPorTemplate(t *testing.T) {
	c := novoCenario(t)
	cf, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{4}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := recrutamento.New(c.pool, cf, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rec.LigarFila(c.fila)
	meta := &conviteFalso{}
	rec.LigarMensageiro(meta)
	c.turno.Recrutamento = rec
	agente := sessao.Identidade{TenantID: c.tenant}
	pelaRota, err := rec.Cadastrar(t.Context(), agente, recrutamento.Novo{Nome: "Caio", Vaga: "Estágio", Whatsapp: "75998760001"})
	if err != nil {
		t.Fatal(err)
	}
	outro, err := rec.Cadastrar(t.Context(), agente, recrutamento.Novo{Nome: "Duda", Vaga: "Estágio", Whatsapp: "75998760002"})
	if err != nil {
		t.Fatal(err)
	}
	var idOutro pgtype.UUID
	_ = idOutro.Scan(outro.ID)
	ent, err := rec.Agendar(t.Context(), agente, idOutro, novaEntrevista(t))
	if err != nil {
		t.Fatal(err)
	}
	c.modelo = iateste.Novo(
		iateste.Chamadas(
			ia.Chamada{ID: "1", Nome: ferramentaAgendarEntrevista, Entrada: json.RawMessage(`{"candidatoId":"` + pelaRota.ID +
				`","inicio":"2026-11-10T14:00:00-03:00","fim":"2026-11-10T14:30:00-03:00","linkReuniao":"https://meet.google.com/x"}`)},
			ia.Chamada{ID: "2", Nome: ferramentaConvidarEntrevista, Entrada: json.RawMessage(`{"entrevistaId":"` + ent.ID + `","template":"convite_entrevista"}`)},
		),
		iateste.Chamadas(enviarTexto("3", "Entrevista marcada e convite enviado.")),
		iateste.Texto(""),
	)
	c.turno.Modelo = c.modelo
	conv := c.receber(t, "5511900000449", "pode marcar a entrevista do Caio amanhã às 14h")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM entrevistas e JOIN candidatos ca ON (ca.tenant_id, ca.id) = (e.tenant_id, e.candidato_id)
		WHERE e.tenant_id = $1 AND e.criado_por IS NULL AND e.tarefa_id IS NOT NULL AND ca.status = 'agendado'`, c.tenant); n != 2 {
		t.Fatalf("entrevistas do agente com tarefa = %d, quero 2", n)
	}
	job := &river.Job[recrutamento.ConvidarArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 5},
		Args: recrutamento.ConvidarArgs{TenantID: c.tenant.String(), EntrevistaID: ent.ID}}
	if err := recrutamento.NovoConvidador(rec).Work(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	if len(meta.enviados) != 1 || meta.enviados[0].Template != "convite_entrevista" {
		t.Fatalf("convite pela ferramenta = %+v, quero o template", meta.enviados)
	}
	decisaoNaoEDoAgente(t, rec, c.tenant, outro.ID)
}

// decisaoNaoEDoAgente: contratar é de pessoa; com a credencial do agente (papel atendente) a rota responde 403.
func decisaoNaoEDoAgente(t *testing.T, rec *recrutamento.Servico, tenant pgtype.UUID, candidato string) {
	t.Helper()
	mux := http.NewServeMux()
	for _, r := range rec.Rotas(identidadeFixa{TenantID: tenant, Papel: sessao.Atendente}) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/candidatos/"+candidato+"/decisao", bytes.NewBufferString(`{"decisao":"aprovado"}`))
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "agente", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("decisão pelo agente = %d, quero 403", w.Code)
	}
	for _, f := range ferramentas {
		if f.Nome == "decidir_candidato" || f.Nome == "decidir_assinatura" {
			t.Fatalf("o agente ganhou a ferramenta %s", f.Nome)
		}
	}
}

func novaEntrevista(t *testing.T) recrutamento.NovaEntrevista {
	t.Helper()
	var n recrutamento.NovaEntrevista
	if err := json.Unmarshal([]byte(`{"inicio":"2026-11-11T10:00:00-03:00","fim":"2026-11-11T10:30:00-03:00","linkReuniao":"https://meet.google.com/y"}`), &n); err != nil {
		t.Fatal(err)
	}
	return n
}
