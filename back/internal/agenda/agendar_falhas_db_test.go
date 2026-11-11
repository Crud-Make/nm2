package agenda

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
)

// Spec 047 parte A: falhas e bordas (QA volta 1).

func (a agendaDeTeste) contatoDe(t *testing.T, e escritorio) pgtype.UUID {
	t.Helper()
	var c pgtype.UUID
	if err := a.m.pool.QueryRow(t.Context(), "SELECT contato_id FROM conversas WHERE id = $1", e.conversa).Scan(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAgendar_ConversaDeOutroContatoOuTenantDa404(t *testing.T) {
	a := novoAgendar(t)
	outroContato := novoEscritorioNoTenant(t, a, a.e.tenant)
	casos := map[string]pgtype.UUID{"outro contato": outroContato, "outro escritório": a.outro.conversa}
	for nome, conv := range casos {
		if _, err := a.m.GerarLink(t.Context(), a.e.tenant, a.contatoDe(t, a.e), conv, "usuario"); !errors.Is(err, ErrNaoEncontrada) {
			t.Errorf("%s = %v, quero ErrNaoEncontrada", nome, err)
		}
	}
	c, _, _ := a.pedir(t, "atendente", http.MethodPost, "/v1/contatos/"+a.contatoDe(t, a.e).String()+"/link-agendamento",
		`{"conversaId":"`+a.outro.conversa.String()+`"}`)
	if c != http.StatusNotFound {
		t.Errorf("rota com conversa do B = %d, quero 404", c)
	}
}

// novoEscritorioNoTenant cria outro contato com conversa no mesmo escritório e devolve a conversa.
func novoEscritorioNoTenant(t *testing.T, a agendaDeTeste, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var conv pgtype.UUID
	err := a.m.pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo)
		VALUES ($1, 'whatsapp', '5511999') RETURNING tenant_id, id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT tenant_id, id, 'whatsapp', now() FROM c
		RETURNING id`, tenant).Scan(&conv)
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func TestAgendar_GoogleOcupadoSomeEForaNaoDerruba(t *testing.T) {
	a := novoAgendar(t)
	a.conectar(t, a.e)
	token := a.gerar(t, a.e)
	antes, err := a.m.VerLink(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	primeiro := antes.Horarios[0]
	a.g.ocupados = []google.Bloco{{Inicio: primeiro.Inicio, Fim: primeiro.Fim}}
	depois, err := a.m.VerLink(t.Context(), token)
	if err != nil || depois.Horarios[0].Inicio.Equal(primeiro.Inicio) || len(depois.Horarios) != len(antes.Horarios)-1 {
		t.Errorf("com o Google ocupado o primeiro horário devia sumir: %v, %v", depois.Horarios[:1], err)
	}
	a.g.erro = google.ErrIndisponivel
	fora, err := a.m.VerLink(t.Context(), token)
	if err != nil || len(fora.Horarios) != len(antes.Horarios) {
		t.Errorf("Google fora = %d horários, %v; quero a agenda interna (%d)", len(fora.Horarios), err, len(antes.Horarios))
	}
}

// Cenário 5: um escritório segurando o lock não segura a reserva do outro.
func TestAgendar_LockDeUmTenantNaoSeguraOutro(t *testing.T) {
	a := novoAgendar(t)
	tx, err := a.m.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := db.New(tx).TravarAgendaTenant(t.Context(), a.e.tenant); err != nil {
		t.Fatal(err)
	}
	token := a.gerar(t, a.outro)
	v, err := a.m.VerLink(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancelar := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancelar()
	if _, err := a.m.Reservar(ctx, token, v.Horarios[0].Inicio, ""); err != nil {
		t.Errorf("B reservando com o lock de A preso = %v, quero sem esperar", err)
	}
}

func TestAgendar_CorpoGrandeNaRotaPublicaDa413(t *testing.T) {
	a := novoAgendar(t)
	token := a.gerar(t, a.e)
	corpo := `{"inicio":"2026-10-26T11:00:00-03:00","x":"` + strings.Repeat("a", corpoMaxPublico) + `"}`
	if c, _, _ := a.pedir(t, "", http.MethodPost, "/v1/publico/agendar/"+token, corpo); c != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo de %d bytes = %d, quero 413", len(corpo), c)
	}
}

type confirmadorFalso struct{ err error }

func (c confirmadorFalso) Confirmar(context.Context, Confirmacao) error { return c.err }

// Cenário 6 e "Meta fora do ar": recusa vira nota e a reserva vale; falha temporária volta para a fila.
func TestConfirmadora_RecusaViraNotaEFalhaRepete(t *testing.T) {
	a := novoAgendar(t)
	token := a.gerar(t, a.e)
	v, err := a.m.VerLink(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.m.Reservar(t.Context(), token, v.Horarios[0].Inicio, ""); err != nil {
		t.Fatal(err)
	}
	job := &river.Job[ConfirmarArgs]{JobRow: &rivertype.JobRow{Attempt: 1},
		Args: ConfirmarArgs{TenantID: a.e.tenant.String(), ConversaID: a.e.conversa.String(), LinkID: a.e.conversa.String(), Texto: "oi"}}
	fora := errors.New("meta fora")
	if err := NovaConfirmadora(a.m.pool, confirmadorFalso{fora}).Work(t.Context(), job); !errors.Is(err, fora) {
		t.Errorf("falha temporária = %v, quero repetir", err)
	}
	recusa := &ConfirmacaoRecusadaError{Motivo: "sem template"}
	if err := NovaConfirmadora(a.m.pool, confirmadorFalso{recusa}).Work(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	var notas, marcados int
	err = a.m.pool.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM notas_conversa WHERE conversa_id = $1 AND texto LIKE '%não foi enviada%'),
		(SELECT count(*) FROM atendimentos_marcados WHERE tenant_id = $2 AND status = 'marcado')`, a.e.conversa, a.e.tenant).
		Scan(&notas, &marcados)
	if err != nil || notas != 1 || marcados != 1 {
		t.Errorf("notas de falha, marcados = %d, %d (%v); quero 1 e 1", notas, marcados, err)
	}
}
