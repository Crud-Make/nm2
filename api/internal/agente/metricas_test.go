package agente

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// versaoID é o id da versão número n do Atendimento do tenant.
func (a ambiente) versaoID(t *testing.T, tenant pgtype.UUID, n int) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `SELECT v.id FROM versoes_agente v JOIN agentes g ON g.tenant_id = v.tenant_id
		AND g.id = v.agente_id WHERE v.tenant_id = $1 AND g.papel = 'atendimento' AND v.numero = $2`, tenant, n).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// turnoMedido grava um turno da versão com a duração dada até o fim.
func (a ambiente) turnoMedido(t *testing.T, tenant, versao pgtype.UUID, resultado string, duracao time.Duration, vetos ...string) {
	t.Helper()
	inicio := time.Now().Add(-time.Hour)
	conv, msg := a.novaConversa(t, tenant, "Cliente", "oi", inicio)
	id := a.turnoGravado(t, tenant, conv, msg, resultado, "", inicio, vetos...)
	if _, err := a.pool.Exec(t.Context(), `UPDATE turnos_agente SET versao_id = $3, terminado_em = iniciado_em + make_interval(secs => $4)
		WHERE tenant_id = $1 AND id = $2`, tenant, id, versao, duracao.Seconds()); err != nil {
		t.Fatal(err)
	}
}

// resumoCru é o JSON do resumo como chega, para ver o que ficou ausente.
func (a ambiente) resumoCru(t *testing.T, cookie string) map[string]any {
	t.Helper()
	resp := a.chamar(t, http.MethodGet, "/v1/atendimentos/resumo", cookie, "")
	var r map[string]any
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &r) != nil {
		t.Fatalf("resumo = %d %s", resp.Code, resp.Body)
	}
	return r
}

// Spec 052, cenários 1, 2 e 4: média e mediana da 1ª resposta e % do material; sem base, o campo some; B não vê A.
func TestResumo_PrimeiraRespostaEMaterial(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	for _, tenant := range []pgtype.UUID{a.tenantA, a.tenantB} {
		if _, err := a.m.Listar(t.Context(), tenant); err != nil { // cria os papéis
			t.Fatal(err)
		}
	}
	a.m.acerto = func(_ context.Context, tenant, _ pgtype.UUID, _ time.Time) (int64, int64, error) {
		if tenant == a.tenantA {
			return 4, 3, nil
		}
		return 0, 0, nil
	}
	vazio := a.resumoCru(t, "atend-a")
	for _, c := range []string{"primeiraRespostaMedioSegundos", "primeiraRespostaMedianaSegundos"} {
		if _, tem := vazio[c]; tem {
			t.Errorf("sem atendimento, %s = %v; quero ausente", c, vazio[c])
		}
	}
	v1 := a.versaoID(t, a.tenantA, 1)
	for _, d := range []time.Duration{10 * time.Second, 20 * time.Second, time.Minute} {
		a.turnoMedido(t, a.tenantA, v1, "respondeu", d)
	}
	a.turnoMedido(t, a.tenantA, v1, "passou", time.Hour)
	r := a.resumoCru(t, "atend-a")
	if r["primeiraRespostaMedioSegundos"] != 30.0 || r["primeiraRespostaMedianaSegundos"] != 20.0 || r["conhecimentoPctBom"] != 75.0 {
		t.Errorf("resumo do A = %v; quero média 30, mediana 20, material 75", r)
	}
	b := a.resumoCru(t, "admin-b")
	for _, c := range []string{"primeiraRespostaMedioSegundos", "primeiraRespostaMedianaSegundos", "conhecimentoPctBom"} {
		if _, tem := b[c]; tem {
			t.Errorf("B sem dado, %s = %v; quero ausente", c, b[c])
		}
	}
}

// Spec 052, cenários 3 e 4: vetos contados por versão, o mais comum primeiro; versão sem veto = []; B não vê A.
func TestVersoes_VetosPorTipo(t *testing.T) {
	a := novoAmbiente(t)
	a.canais[a.tenantA] = true
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas), 200)
	a.agente(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 200)
	v1, v2 := a.versaoID(t, a.tenantA, 1), a.versaoID(t, a.tenantA, 2)
	a.turnoMedido(t, a.tenantA, v1, "passou", time.Second, "preco", "prazo")
	a.turnoMedido(t, a.tenantA, v1, "passou", time.Second, "preco")
	vs := a.versoes(t, "admin-a", PapelAtendimento)
	quer := map[int32][]Contagem{2: {}, 1: {{Codigo: "preco", Vezes: 2}, {Codigo: "prazo", Vezes: 1}}}
	for _, v := range vs {
		if !slices.Equal(v.VetosPorTipo, quer[v.Numero]) {
			t.Errorf("versão %d: vetos = %+v, quero %+v", v.Numero, v.VetosPorTipo, quer[v.Numero])
		}
	}
	a.turnoMedido(t, a.tenantA, v2, "passou", time.Second, "prazo")
	if g := a.listar(t, "admin-a")[PapelAtendimento]; !slices.Equal(g.Publicada.VetosPorTipo, []Contagem{{Codigo: "prazo", Vezes: 1}}) {
		t.Errorf("publicada: vetos = %+v", g.Publicada.VetosPorTipo)
	}
	for _, v := range a.versoes(t, "admin-b", PapelAtendimento) {
		if len(v.VetosPorTipo) != 0 {
			t.Errorf("B vê vetos do A: %+v", v.VetosPorTipo)
		}
	}
}
