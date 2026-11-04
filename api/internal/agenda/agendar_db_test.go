package agenda

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

// Spec 047 parte A: cenários 1 a 6, 8 e o isolamento de tenant, contra Postgres de verdade.

func novoAgendar(t *testing.T) agendaDeTeste {
	t.Helper()
	a := novaAgendaDeTeste(t)
	fila, err := river.NewClient(riverpgxv5.New(a.m.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	a.m.LigarAgendamento("https://nm.invalid", fila)
	for _, e := range []escritorio{a.e, a.outro} {
		c := configPadrao()
		c.Endereco, c.NomeEscritorio = "Rua A, 1", "Escritório"
		if _, err := a.m.SalvarConfigAgendamento(t.Context(), e.tenant, e.admin, c); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

// gerar devolve o token do link novo do contato da conversa do escritório.
func (a agendaDeTeste) gerar(t *testing.T, e escritorio) string {
	t.Helper()
	var contato pgtype.UUID
	if err := a.m.pool.QueryRow(t.Context(), "SELECT contato_id FROM conversas WHERE id = $1", e.conversa).Scan(&contato); err != nil {
		t.Fatal(err)
	}
	l, err := a.m.GerarLink(t.Context(), e.tenant, contato, e.conversa, "ia")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(l.URL, "https://nm.invalid/agendar/")
}

func TestAgendar_ReservaUmaVezComNotaEConfirmacao(t *testing.T) {
	a := novoAgendar(t)
	token := a.gerar(t, a.e)
	v, err := a.m.VerLink(t.Context(), token)
	if err != nil || v.Usado || len(v.Horarios) == 0 || v.Endereco != "Rua A, 1" {
		t.Fatalf("VerLink = %+v, %v", v, err)
	}
	// segunda 10h + 1 h de antecedência: o primeiro é 11h; 12h–13h é pausa.
	if h := v.Horarios[0]; h.Inicio.In(a.m.fuso).Hour() != 11 || !h.Preferido {
		t.Errorf("primeiro horário = %v, quero 11h preferido", h)
	}
	if _, err := a.m.Reservar(t.Context(), token, v.Horarios[0].Inicio, "telefone"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.m.Reservar(t.Context(), token, v.Horarios[1].Inicio, ""); !errors.Is(err, ErrLinkUsado) {
		t.Errorf("segunda reserva = %v, quero ErrLinkUsado", err)
	}
	usado, err := a.m.VerLink(t.Context(), token)
	if err != nil || !usado.Usado || !usado.MarcadoPara.Inicio.Equal(v.Horarios[0].Inicio) {
		t.Errorf("link usado = %+v, %v", usado, err)
	}
	a.conferirEfeitos(t, v.Horarios[0].Inicio)
}

// conferirEfeitos: uma nota interna, um job de confirmação e uma tarefa com prazo no início (cenário 6).
func (a agendaDeTeste) conferirEfeitos(t *testing.T, inicio time.Time) {
	t.Helper()
	var notas, jobs, tarefas int
	err := a.m.pool.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM notas_conversa WHERE conversa_id = $1),
		(SELECT count(*) FROM river_job WHERE kind = 'agenda_confirmar_agendamento' AND args->>'conversaId' = $1::text),
		(SELECT count(*) FROM tarefas WHERE tenant_id = $2 AND prazo = $3)`, a.e.conversa, a.e.tenant, inicio).
		Scan(&notas, &jobs, &tarefas)
	if err != nil || notas != 1 || jobs != 1 || tarefas != 1 {
		t.Errorf("notas, jobs, tarefas = %d, %d, %d (%v); quero 1 de cada", notas, jobs, tarefas, err)
	}
}

func TestAgendar_CorridaNoMesmoHorario(t *testing.T) {
	a := novoAgendar(t)
	t1, t2 := a.gerar(t, a.e), a.gerar(t, a.e)
	v, err := a.m.VerLink(t.Context(), t1)
	if err != nil {
		t.Fatal(err)
	}
	inicio := v.Horarios[0].Inicio
	var wg sync.WaitGroup
	erros := make([]error, 2)
	for i, tk := range []string{t1, t2} {
		wg.Go(func() { _, erros[i] = a.m.Reservar(t.Context(), tk, inicio, "presencial") })
	}
	wg.Wait()
	ok, ocupado := 0, 0
	for _, err := range erros {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrHorarioOcupado):
			ocupado++
		default:
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if ok != 1 || ocupado != 1 {
		t.Errorf("ok, ocupado = %d, %d; quero 1 e 1", ok, ocupado)
	}
	// Outro escritório no mesmo horário não é afetado (cenário 5).
	if _, err := a.m.Reservar(t.Context(), a.gerar(t, a.outro), inicio, ""); err != nil {
		t.Errorf("outro escritório no mesmo horário = %v", err)
	}
}

func TestAgendar_LinkInvalidoExpiradoEOutroTenant(t *testing.T) {
	a := novoAgendar(t)
	if _, err := a.m.VerLink(t.Context(), "nao-e-token"); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("token torto = %v", err)
	}
	if _, err := a.m.VerLink(t.Context(), strings.Repeat("A", 43)); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("token inexistente = %v", err)
	}
	token := a.gerar(t, a.e)
	if _, err := a.m.pool.Exec(t.Context(), "UPDATE links_agendamento SET expira_em = now() - interval '1 minute' WHERE tenant_id = $1", a.e.tenant); err != nil {
		t.Fatal(err)
	}
	a.m.agora = time.Now
	if _, err := a.m.VerLink(t.Context(), token); !errors.Is(err, ErrLinkExpirado) {
		t.Errorf("link vencido = %v", err)
	}
	var contatoA pgtype.UUID
	if err := a.m.pool.QueryRow(t.Context(), "SELECT contato_id FROM conversas WHERE id = $1", a.e.conversa).Scan(&contatoA); err != nil {
		t.Fatal(err)
	}
	if _, err := a.m.GerarLink(t.Context(), a.outro.tenant, contatoA, pgtype.UUID{}, "usuario"); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B gerando link para contato de A = %v, quero ErrNaoEncontrada", err)
	}
}

func TestAgendar_Rotas401E429(t *testing.T) {
	a := novoAgendar(t)
	if c, _, _ := a.pedir(t, "", http.MethodGet, "/v1/agenda/config", ""); c != http.StatusUnauthorized {
		t.Errorf("config sem sessão = %d", c)
	}
	if c, _, _ := a.pedir(t, "atendente", http.MethodPut, "/v1/agenda/config", "{}"); c != http.StatusForbidden {
		t.Errorf("PUT config de atendente = %d", c)
	}
	token := a.gerar(t, a.e)
	if c, corpo, _ := a.pedir(t, "", http.MethodGet, "/v1/publico/agendar/"+token, ""); c != http.StatusOK || corpo["primeiroNome"] == nil {
		t.Errorf("GET público = %d %v", c, corpo)
	}
	ultimo := 0
	for range 30 {
		ultimo, _, _ = a.pedir(t, "", http.MethodGet, "/v1/publico/agendar/"+token, "")
	}
	if ultimo != http.StatusTooManyRequests {
		t.Errorf("31º pedido do mesmo IP = %d, quero 429", ultimo)
	}
}
