package minutas

import (
	"net/http"
	"testing"
)

// Spec 019, itens 10 e 16 (decisão 017): os fatos da minuta saem no barramento uma vez, só com ids.

func (e ambiente) eventos(t *testing.T, nome, chave string) int {
	t.Helper()
	return e.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2 AND chave = $3
		AND dados ?& array['minutaId'] AND NOT dados ? 'titulo'`, e.a.tenant, nome, chave)
}

// Dado uma minuta pedida, quando a geração termina e o job repete, então pedida e gerada saem uma vez cada e o aviso
// "Minuta pronta" abre uma vez, apontando a minuta.
func TestEventosEAvisoDaMinutaPronta(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c61")
	e.gerar(t, m.ID)
	e.gerar(t, m.ID)
	if n := e.eventos(t, "minuta.pedida.v1", m.ID); n != 1 {
		t.Errorf("minuta.pedida.v1 = %d, quero 1", n)
	}
	if n := e.eventos(t, "minuta.gerada.v1", m.ID); n != 1 {
		t.Errorf("minuta.gerada.v1 = %d, quero 1", n)
	}
	if n := e.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'minuta_pronta' AND ref_tipo = 'minuta'
		AND ref_id = $2::uuid AND corpo LIKE '"Petição inicial"%'`, e.a.tenant, m.ID); n != 1 {
		t.Errorf("avisos minuta_pronta = %d, quero 1", n)
	}
	if n := e.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1`, e.b.tenant); n != 0 {
		t.Errorf("aviso no outro escritório: %d", n)
	}
}

func (e ambiente) avisosProntos(t *testing.T) int {
	t.Helper()
	return e.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'minuta_pronta'`, e.a.tenant)
}

// Dado uma minuta sigilosa, quando a geração termina, então nenhum aviso abre (o aviso é do escritório todo, item 15),
// mas o evento sai.
func TestMinutaSigilosaProntaNaoAbreAviso(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c65")
	e.exec(t, "UPDATE minutas SET sigilosa = true WHERE id = $1", m.ID)
	e.gerar(t, m.ID)
	if n := e.avisosProntos(t); n != 0 {
		t.Errorf("avisos minuta_pronta de sigilosa = %d, quero 0", n)
	}
	if n := e.eventos(t, "minuta.gerada.v1", m.ID); n != 1 {
		t.Errorf("minuta.gerada.v1 = %d, quero 1", n)
	}
}

// Dado uma minuta pronta, quando é exportada duas vezes e descartada duas vezes, então sai uma exportada da versão e
// uma descartada.
func TestEventosDeExportarEDescartar(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c62")
	e.gerar(t, m.ID)
	for range 2 {
		if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/docx", "sessao-a", ""); r.Code != http.StatusOK {
			t.Fatalf("docx = %d", r.Code)
		}
	}
	for range 2 {
		if r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/descartar", "sessao-a", ""); r.Code != http.StatusOK {
			t.Fatalf("descartar = %d", r.Code)
		}
	}
	if n := e.eventos(t, "minuta.exportada.v1", m.ID+":v1"); n != 1 {
		t.Errorf("minuta.exportada.v1 = %d, quero 1", n)
	}
	if n := e.eventos(t, "minuta.descartada.v1", m.ID); n != 1 {
		t.Errorf("minuta.descartada.v1 = %d, quero 1", n)
	}
}

// Dado uma minuta descartada, quando quem criou a apaga, então sai minuta.apagada.v1.
func TestEventoDeApagar(t *testing.T) {
	e := novoAmbiente(t)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c63")
	e.exec(t, "UPDATE minutas SET estado = 'falhou' WHERE id = $1", m.ID)
	if r := e.chamar(t, http.MethodDelete, "/v1/minutas/"+m.ID, "sessao-a", ""); r.Code != http.StatusNoContent {
		t.Fatalf("apagar = %d %s", r.Code, r.Body)
	}
	if n := e.eventos(t, "minuta.apagada.v1", m.ID); n != 1 {
		t.Errorf("minuta.apagada.v1 = %d, quero 1", n)
	}
}

// Dado um lote, quando é pedido duas vezes e o molde aprovado duas vezes, então lote_pedido e molde_aprovado saem uma
// vez; o molde pronto não abre aviso (o lote tem a tela própria).
func TestEventosDoLote(t *testing.T) {
	e := novoAmbiente(t, redacao("Molde")...)
	outro := novoContato(t, e, e.a.tenant)
	corpo := `{"contatoIds":["` + e.a.contato.String() + `","` + outro.String() + `"],"titulo":"Revisional","instrucao":"",` +
		`"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c64"}`
	l := e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted)
	e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted)
	e.gerar(t, l.MoldeMinutaID)
	if n := e.avisosProntos(t); n != 0 {
		t.Errorf("avisos minuta_pronta do lote = %d, quero 0", n)
	}
	for range 2 {
		e.lote(t, "POST", "/v1/lotes/"+l.ID+"/aprovar-molde", "", http.StatusAccepted)
	}
	for _, nome := range []string{"minuta.lote_pedido.v1", "minuta.molde_aprovado.v1"} {
		if n := e.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2 AND chave = $3
			AND dados->>'moldeMinutaId' = $4`, e.a.tenant, nome, l.ID, l.MoldeMinutaID); n != 1 {
			t.Errorf("%s = %d, quero 1", nome, n)
		}
	}
}
