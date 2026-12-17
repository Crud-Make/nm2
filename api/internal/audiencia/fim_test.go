package audiencia

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 081, item 1: término previsto depois do início e em até 12 horas; null limpa; o início novo não ajusta o fim.

const inicioFim = "2027-03-10T10:00:00-03:00"

func TestCriar_TerminoPrevisto(t *testing.T) {
	casos := map[string]string{"": "", "2027-03-10T11:30:00-03:00": "", "2027-03-10T22:00:00-03:00": "",
		"2027-03-10T09:00:00-03:00": tituloFim, inicioFim: tituloFim, "2027-03-10T23:00:00-03:00": tituloFim, "amanhã": tituloFim}
	for fim, quer := range casos {
		c := corpoCriar{ClienteID: "0193b1f0-0000-7000-8000-000000000001", Tipo: "conciliacao", DataHora: inicioFim, DataHoraFim: fim}
		var n NovaAudiencia
		if got := c.nova(&n); got != quer {
			t.Errorf("fim %q: %q, quer %q", fim, got, quer)
		}
		if quer == "" && n.DataHoraFim.Valid != (fim != "") {
			t.Errorf("fim %q gravaria %+v", fim, n.DataHoraFim)
		}
	}
}

// editar aplica o PATCH como o handler: corpo JSON, mudanca e Editar.
func editar(t *testing.T, b Banco, tenant, id pgtype.UUID, corpo string) (Detalhe, int, string) {
	t.Helper()
	var c corpoEditar
	if err := json.Unmarshal([]byte(corpo), &c); err != nil {
		t.Fatal(err)
	}
	p := db.EditarAudienciaParams{TenantID: tenant, ID: id}
	if st, titulo := c.mudanca(&p); titulo != "" {
		return Detalhe{}, st, titulo
	}
	d, err := Editar(t.Context(), b, tenant, p)
	switch {
	case errors.Is(err, ErrFimInvalido):
		return d, http.StatusUnprocessableEntity, tituloFim
	case errors.Is(err, ErrNaoEncontrada):
		return d, http.StatusNotFound, tituloNaoEncontrada
	case err != nil:
		t.Fatal(err)
	}
	return d, http.StatusOK, ""
}

func TestEditar_TerminoPrevisto(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a := criarComBarema(t, pool, e, "")
	if _, _, titulo := editar(t, pool, e.tenant, a.ID, `{"dataHora":"`+inicioFim+`"}`); titulo != "" {
		t.Fatal(titulo)
	}
	d, _, titulo := editar(t, pool, e.tenant, a.ID, `{"dataHoraFim":"2027-03-10T11:00:00-03:00"}`)
	if titulo != "" || d.DataHoraFim == nil || !d.DataHoraFim.Equal(time.Date(2027, 3, 10, 14, 0, 0, 0, time.UTC)) {
		t.Fatalf("gravar fim: %+v %q", d.DataHoraFim, titulo)
	}
	for _, corpo := range []string{`{"dataHoraFim":"2027-03-10T09:59:00-03:00"}`, `{"dataHoraFim":"` + inicioFim + `"}`,
		`{"dataHoraFim":"2027-03-10T23:00:00-03:00"}`, `{"dataHora":"2027-03-10T12:00:00-03:00"}`,
		`{"dataHora":"2027-03-09T10:00:00-03:00"}`} {
		if _, st, titulo := editar(t, pool, e.tenant, a.ID, corpo); st != http.StatusUnprocessableEntity || titulo != tituloFim {
			t.Errorf("%s: %d %q", corpo, st, titulo)
		}
	}
	d, _, _ = editar(t, pool, e.tenant, a.ID, `{"local":"Sala 2"}`)
	if d.DataHoraFim == nil {
		t.Fatal("campo ausente limpou o fim")
	}
	_, _, titulo = editar(t, pool, e.tenant, a.ID, `{"dataHora":"2027-03-10T09:00:00-03:00","dataHoraFim":"2027-03-10T10:30:00-03:00"}`)
	if titulo != "" {
		t.Fatalf("mudar início e fim juntos: %q", titulo)
	}
	limparFim(t, pool, e, outro, a.ID)
}

// limparFim: outro escritório não mexe; null limpa; sem fim a lista omite dataHoraFim.
func limparFim(t *testing.T, pool Banco, e, outro escritorio, id pgtype.UUID) {
	t.Helper()
	if _, st, _ := editar(t, pool, outro.tenant, id, `{"dataHoraFim":null}`); st != http.StatusNotFound {
		t.Fatalf("outro escritório mexeu no fim: %d", st)
	}
	d, _, _ := editar(t, pool, e.tenant, id, `{"dataHoraFim":null}`)
	if d.DataHoraFim != nil {
		t.Fatalf("null não limpou: %v", d.DataHoraFim)
	}
	lista, err := Listar(t.Context(), pool, e.tenant, db.ListarAudienciasParams{Limite: 50}, 1)
	if err != nil || len(lista.Itens) != 1 || lista.Itens[0].DataHoraFim != nil {
		t.Fatalf("lista: %+v %v", lista, err)
	}
	if b, _ := json.Marshal(lista.Itens[0]); temFim(b) {
		t.Fatal("dataHoraFim nulo saiu no JSON")
	}
}

func temFim(b []byte) bool {
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	_, ok := m["dataHoraFim"]
	return ok
}
