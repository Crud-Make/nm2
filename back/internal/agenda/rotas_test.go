package agenda

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários da spec 006 cobertos pela rota, com o Google falso na fronteira: 1, 3, 4, 5, 7 a 13 e 16.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// googleFalso é o Google e a agenda ao mesmo tempo; guarda o que o módulo mandou.
type googleFalso struct {
	ocupados []google.Bloco
	eventos  map[string]google.Evento
	apagados []string
	erro     error // devolvido por freeBusy, criar e apagar
	revelha  error // devolvido pelo Evento
}

func (g *googleFalso) URLAutorizacao(state string) string {
	return "https://google.invalid/auth?state=" + state
}
func (g *googleFalso) Trocar(context.Context, string) ([]byte, error)     { return []byte(`{"t":1}`), nil }
func (g *googleFalso) Agenda(context.Context, []byte) (Calendario, error) { return g, nil }
func (g *googleFalso) Calendarios(context.Context) ([]google.Calendario, error) {
	return []google.Calendario{{ID: "primary", Nome: "Principal", Principal: true}, {ID: "cal2", Nome: "Escritório"}}, g.erro
}
func (g *googleFalso) Livres(context.Context, string, time.Time, time.Time) ([]google.Bloco, error) {
	return g.ocupados, g.erro
}
func (g *googleFalso) CriarEvento(_ context.Context, _, chave string, e google.NovoEvento) (google.Evento, error) {
	if g.erro != nil {
		return google.Evento{}, g.erro
	}
	ev := google.Evento{ID: google.IDEvento(chave), Link: "https://google.invalid/" + chave, Inicio: e.Inicio, Fim: e.Fim}
	g.eventos[ev.ID] = ev
	return ev, nil
}
func (g *googleFalso) Evento(_ context.Context, _, id string) (google.Evento, error) {
	return g.eventos[id], g.revelha
}
func (g *googleFalso) ApagarEvento(_ context.Context, _, id string) error {
	g.apagados = append(g.apagados, id)
	return g.erro
}

type agendaDeTeste struct {
	h      http.Handler
	m      *Modulo
	g      *googleFalso
	e      escritorio
	outro  escritorio
	sessao sessoesFalsas
}

// segunda, 26/10/2026, 10h em São Paulo: os horários livres começam às 12h.
var agoraFixa = time.Date(2026, 10, 26, 10, 0, 0, 0, time.FixedZone("BRT", -3*3600))

func novaAgendaDeTeste(t *testing.T) agendaDeTeste {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString([]byte("chave-de-teste-com-32-bytes-ok!!")))
	if err != nil {
		t.Fatal(err)
	}
	g := &googleFalso{eventos: map[string]google.Evento{}}
	m, err := New(pool, c, g, []byte("chave-do-state"))
	if err != nil {
		t.Fatal(err)
	}
	m.agora = func() time.Time { return agoraFixa }
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	s := sessoesFalsas{
		"admin":     {SessaoID: novaChave(t, pool), TenantID: a.tenant, UsuarioID: a.admin, Papel: sessao.Admin},
		"atendente": {SessaoID: novaChave(t, pool), TenantID: a.tenant, UsuarioID: a.admin, Papel: sessao.Atendente},
		"outro":     {SessaoID: novaChave(t, pool), TenantID: b.tenant, UsuarioID: b.admin, Papel: sessao.Admin},
	}
	return agendaDeTeste{h: servidor.New(pool, "teste", m.Rotas(s)...), m: m, g: g, e: a, outro: b, sessao: s}
}

func (a agendaDeTeste) conectar(t *testing.T, e escritorio) {
	t.Helper()
	cifrado, err := a.m.cifra.Cifrar([]byte(`{"t":1}`), e.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	err = db.New(a.m.pool).ConectarAgenda(t.Context(), db.ConectarAgendaParams{TenantID: e.tenant, TokenCifrado: cifrado, ConectadaPor: e.admin})
	if err != nil {
		t.Fatal(err)
	}
}

func (a agendaDeTeste) pedir(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any, http.Header) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida) // corpo vazio fica nil
	return w.Code, saida, w.Header()
}

func (a agendaDeTeste) marcar(t *testing.T, token string, conversa pgtype.UUID, inicio, chave string) (int, map[string]any) {
	t.Helper()
	corpo := `{"inicio":"` + inicio + `","chaveIdempotencia":"` + chave + `"}`
	codigo, saida, _ := a.pedir(t, token, http.MethodPost, "/v1/conversas/"+conversa.String()+"/reunioes", corpo)
	return codigo, saida
}

const terca14h = "2026-10-27T14:00:00-03:00"

func TestAgenda_SemSessaoOu_SemPapel(t *testing.T) {
	a := novaAgendaDeTeste(t)
	for _, caminho := range []string{"/v1/agenda", "/v1/agenda/horarios-livres", "/v1/conversas/" + a.e.conversa.String() + "/reunioes"} {
		if c, _, _ := a.pedir(t, "", http.MethodGet, caminho, ""); c != http.StatusUnauthorized {
			t.Errorf("GET %s sem cookie = %d, quero 401", caminho, c)
		}
	}
	for _, caminho := range []string{"/v1/agenda/google/conectar", "/v1/agenda/calendarios"} {
		if c, _, _ := a.pedir(t, "atendente", http.MethodGet, caminho, ""); c != http.StatusForbidden {
			t.Errorf("GET %s como atendente = %d, quero 403", caminho, c)
		}
	}
	if c, _, _ := a.pedir(t, "atendente", http.MethodPut, "/v1/agenda/calendario", `{"calendarioId":"x"}`); c != http.StatusForbidden {
		t.Errorf("PUT calendario como atendente = %d, quero 403", c)
	}
}

func TestMarcar_RegrasDeNegocio(t *testing.T) {
	a := novaAgendaDeTeste(t)
	chave := novaChave(t, a.m.pool).String()
	if c, _ := a.marcar(t, "atendente", a.e.conversa, terca14h, chave); c != http.StatusConflict {
		t.Fatalf("sem agenda conectada = %d, quero 409", c)
	}
	a.conectar(t, a.e)
	c, r := a.marcar(t, "atendente", a.e.conversa, terca14h, chave)
	if c != http.StatusCreated || r["status"] != "marcada" {
		t.Fatalf("marcar = %d %v, quero 201 marcada", c, r)
	}
	c2, r2 := a.marcar(t, "atendente", a.e.conversa, terca14h, chave)
	if c2 != http.StatusCreated || r2["id"] != r["id"] || len(a.g.eventos) != 1 {
		t.Errorf("mesma chave = %d %v com %d eventos, quero a mesma reunião e 1 evento", c2, r2["id"], len(a.g.eventos))
	}
	if c, _ := a.marcar(t, "atendente", a.e.conversa, "2026-10-28T10:00:00-03:00", novaChave(t, a.m.pool).String()); c != http.StatusConflict {
		t.Errorf("segunda reunião futura = %d, quero 409", c)
	}
	if c, _ := a.marcar(t, "outro", a.e.conversa, terca14h, novaChave(t, a.m.pool).String()); c != http.StatusNotFound {
		t.Errorf("conversa de outro tenant = %d, quero 404", c)
	}
}

func TestMarcar_ForaDoAtendimentoEOcupado(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	for _, caso := range []struct{ nome, quando string }{
		{"passado", "2026-10-26T09:00:00-03:00"}, {"domingo", "2026-11-01T14:00:00-03:00"},
		{"antes das 9h", "2026-10-27T08:00:00-03:00"}, {"18h", "2026-10-27T18:00:00-03:00"}, {"meia hora", "2026-10-27T14:30:00-03:00"},
	} {
		if c, _ := a.marcar(t, "atendente", a.e.conversa, caso.quando, novaChave(t, a.m.pool).String()); c != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, quero 422", caso.nome, c)
		}
	}
	ini := time.Date(2026, 10, 27, 14, 0, 0, 0, a.m.fuso)
	a.g.ocupados = []google.Bloco{{Inicio: ini.Add(30 * time.Minute), Fim: ini.Add(90 * time.Minute)}}
	if c, _ := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String()); c != http.StatusConflict {
		t.Errorf("horário ocupado = %d, quero 409", c)
	}
	if len(a.g.eventos) != 0 {
		t.Errorf("criou %d eventos num horário ocupado", len(a.g.eventos))
	}
}

func TestMarcar_ReuniaoPassadaNaoBloqueia(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	antes := time.Date(2020, 1, 7, 14, 0, 0, 0, a.m.fuso)
	_, err := db.New(a.m.pool).InserirReuniao(t.Context(), db.InserirReuniaoParams{
		TenantID: a.e.tenant, ConversaID: a.e.conversa, EventoGoogleID: "velho", MarcadaPor: "ia", ChaveIdempotencia: novaChave(t, a.m.pool),
		Inicio: pgtype.Timestamptz{Time: antes, Valid: true}, Fim: pgtype.Timestamptz{Time: antes.Add(time.Hour), Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if c, r := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String()); c != http.StatusCreated {
		t.Fatalf("marcar com reunião passada = %d %v, quero 201", c, r)
	}
}

func TestMarcar_ErrosDoGoogle(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	a.g.erro = google.ErrIndisponivel
	if c, _ := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String()); c != http.StatusServiceUnavailable {
		t.Errorf("Google fora = %d, quero 503", c)
	}
	a.g.erro = google.ErrRevogado
	if c, _ := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String()); c != http.StatusConflict {
		t.Errorf("token revogado = %d, quero 409", c)
	}
	_, estado, _ := a.pedir(t, "atendente", http.MethodGet, "/v1/agenda", "")
	if estado["status"] != "desconectada" {
		t.Errorf("estado depois de revogar = %v, quero desconectada", estado["status"])
	}
}

func TestDesmarcar_IdempotenteEIsolado(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	_, r := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String())
	caminho := "/v1/reunioes/" + r["id"].(string)
	if c, _, _ := a.pedir(t, "outro", http.MethodDelete, caminho, ""); c != http.StatusNotFound {
		t.Errorf("desmarcar de outro tenant = %d, quero 404", c)
	}
	for i := range 2 {
		c, saida, _ := a.pedir(t, "atendente", http.MethodDelete, caminho, "")
		if c != http.StatusOK || saida["status"] != "desmarcada" {
			t.Errorf("desmarcar #%d = %d %v, quero 200 desmarcada", i+1, c, saida)
		}
	}
	if len(a.g.apagados) != 1 {
		t.Errorf("apagou %d vezes no Google, quero 1", len(a.g.apagados))
	}
	if c, _ := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String()); c != http.StatusCreated {
		t.Errorf("marcar de novo depois de desmarcar = %d, quero 201", c)
	}
}

func TestDesmarcar_JaApagadoNoGoogle(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	_, r := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String())
	a.g.erro = google.ErrNaoEncontrado
	if c, saida, _ := a.pedir(t, "atendente", http.MethodDelete, "/v1/reunioes/"+r["id"].(string), ""); c != http.StatusOK || saida["status"] != "desmarcada" {
		t.Errorf("evento já apagado = %d %v, quero 200 desmarcada", c, saida)
	}
}

func TestListarReunioes_RelêAHoraDoGoogle(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	_, r := a.marcar(t, "atendente", a.e.conversa, terca14h, novaChave(t, a.m.pool).String())
	id := google.IDEvento(strings.TrimPrefix(r["link"].(string), "https://google.invalid/"))
	novo := a.g.eventos[id]
	novo.Inicio, novo.Fim = novo.Inicio.Add(time.Hour), novo.Fim.Add(time.Hour)
	a.g.eventos[id] = novo
	c, saida, _ := a.pedir(t, "atendente", http.MethodGet, "/v1/conversas/"+a.e.conversa.String()+"/reunioes", "")
	itens, _ := saida["itens"].([]any)
	if c != http.StatusOK || len(itens) != 1 || !strings.HasPrefix(itens[0].(map[string]any)["inicio"].(string), "2026-10-27T15:00") {
		t.Errorf("listar = %d %v, quero 1 reunião às 15h", c, saida)
	}
	if c, _, _ := a.pedir(t, "outro", http.MethodGet, "/v1/conversas/"+a.e.conversa.String()+"/reunioes", ""); c != http.StatusNotFound {
		t.Errorf("listar de outro tenant = %d, quero 404", c)
	}
}

func TestHorariosLivres_AteTresEmDiasDiferentes(t *testing.T) {
	a := novaAgendaDeTeste(t)
	if c, _, _ := a.pedir(t, "atendente", http.MethodGet, "/v1/agenda/horarios-livres", ""); c != http.StatusConflict {
		t.Fatalf("sem agenda = %d, quero 409", c)
	}
	a.conectar(t, a.e)
	hoje12 := time.Date(2026, 10, 26, 12, 0, 0, 0, a.m.fuso)
	a.g.ocupados = []google.Bloco{{Inicio: hoje12, Fim: hoje12.Add(time.Hour)}}
	c, saida, _ := a.pedir(t, "atendente", http.MethodGet, "/v1/agenda/horarios-livres", "")
	itens, _ := saida["itens"].([]any)
	if c != http.StatusOK || len(itens) != 3 {
		t.Fatalf("horários = %d %v, quero 3", c, saida)
	}
	dias := map[string]bool{}
	for _, it := range itens {
		ini := it.(map[string]any)["inicio"].(string)
		dias[ini[:10]] = true
		if strings.HasPrefix(ini, "2026-10-26T12") {
			t.Errorf("ofereceu horário ocupado %s", ini)
		}
	}
	if len(dias) != 3 {
		t.Errorf("dias = %v, quero 3 dias diferentes", dias)
	}
	if c, _, _ := a.pedir(t, "atendente", http.MethodGet, "/v1/agenda/horarios-livres?de=2026-11-30T10:00:00-03:00&ate=2026-11-29T10:00:00-03:00", ""); c != http.StatusBadRequest {
		t.Errorf("intervalo invertido = %d, quero 400", c)
	}
}

func TestOAuth_StateLigadoASessaoEConexaoGravaCifrado(t *testing.T) {
	a := novaAgendaDeTeste(t)
	c, _, cab := a.pedir(t, "admin", http.MethodGet, "/v1/agenda/google/conectar", "")
	state := strings.TrimPrefix(cab.Get("Location"), "https://google.invalid/auth?state=")
	if c != http.StatusFound || state == "" {
		t.Fatalf("conectar = %d %q, quero 302 com state", c, cab.Get("Location"))
	}
	if c, _, _ := a.pedir(t, "outro", http.MethodGet, "/v1/agenda/google/retorno?code=x&state="+state, ""); c != http.StatusBadRequest {
		t.Errorf("state de outra sessão = %d, quero 400", c)
	}
	_, _, cab = a.pedir(t, "admin", http.MethodGet, "/v1/agenda/google/retorno?code=x&state="+state, "")
	if cab.Get("Location") != "/agenda?conexao=ok" {
		t.Fatalf("retorno = %q, quero /agenda?conexao=ok", cab.Get("Location"))
	}
	ag, err := db.New(a.m.pool).BuscarAgenda(t.Context(), a.e.tenant)
	if err != nil || ag.Status != "conectada" || strings.Contains(string(ag.TokenCifrado), `"t"`) {
		t.Fatalf("agenda = %+v %v, quero conectada e token cifrado", ag.Status, err)
	}
	if _, err := a.m.cifra.Decifrar(ag.TokenCifrado, a.outro.tenant.Bytes[:]); err == nil {
		t.Error("o token decifrou com o tenant de outro escritório")
	}
	_, _, cab = a.pedir(t, "admin", http.MethodGet, "/v1/agenda/google/retorno?error=access_denied&state="+state, "")
	if cab.Get("Location") != "/agenda?conexao=erro" {
		t.Errorf("admin negou = %q, quero /agenda?conexao=erro", cab.Get("Location"))
	}
	a.m.agora = func() time.Time { return agoraFixa.Add(validadeState + time.Minute) }
	if c, _, _ := a.pedir(t, "admin", http.MethodGet, "/v1/agenda/google/retorno?code=x&state="+state, ""); c != http.StatusBadRequest {
		t.Errorf("state vencido = %d, quero 400", c)
	}
}

func TestCalendario_AdminEscolhe(t *testing.T) {
	a := novaAgendaDeTeste(t)
	if c, _, _ := a.pedir(t, "admin", http.MethodGet, "/v1/agenda/calendarios", ""); c != http.StatusConflict {
		t.Fatalf("calendários sem agenda = %d, quero 409", c)
	}
	a.conectar(t, a.e)
	if c, _, _ := a.pedir(t, "admin", http.MethodPut, "/v1/agenda/calendario", `{"calendarioId":"nao-existe"}`); c != http.StatusBadRequest {
		t.Errorf("calendário fora da conta = %d, quero 400", c)
	}
	if c, _, _ := a.pedir(t, "admin", http.MethodPut, "/v1/agenda/calendario", `{"calendarioId":"cal2"}`); c != http.StatusNoContent {
		t.Fatalf("escolher = %d, quero 204", c)
	}
	_, estado, _ := a.pedir(t, "atendente", http.MethodGet, "/v1/agenda", "")
	if estado["calendarioId"] != "cal2" || estado["calendarioNome"] != "Escritório" {
		t.Errorf("estado = %v, quero cal2 Escritório", estado)
	}
	if c, _, _ := a.pedir(t, "admin", http.MethodPut, "/v1/agenda/calendario", strings.Repeat("x", 2000)); c != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", c)
	}
}
