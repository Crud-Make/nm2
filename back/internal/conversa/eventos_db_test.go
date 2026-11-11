package conversa

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 043, ponta a ponta: mensagem recebida vira um evento, e automação e webhook disparam como antes.
func TestMensagemRecebidaPublicaUmEventoEDisparaAutomacaoEWebhook(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	_, err := e.pool.Exec(t.Context(), `INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
		VALUES ($1, 'Planilha', 'https://example.com', '{mensagem.recebida}', '\x00')`, e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.pool.Exec(t.Context(), `INSERT INTO regras_automacao (tenant_id, nome, gatilho, acoes, ativa)
		VALUES ($1, 'Boas-vindas', 'mensagem.recebida', '[]', true)`, e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	e.receber(t, "whatsapp", "5511900000001", "w1", base)
	contar := func(sql string) int {
		var n int
		if err := e.pool.QueryRow(t.Context(), sql, e.tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := contar(`SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'mensagem.recebida.v1'`); n != 1 {
		t.Fatalf("eventos = %d; quero 1", n)
	}
	if n := contar(`SELECT count(*) FROM eventos WHERE tenant_id = $1 AND dados::text LIKE '%Ana%'`); n != 0 {
		t.Fatal("evento gravou o nome do contato")
	}
	if n := contar(`SELECT count(*) FROM river_job WHERE kind = 'automacao.disparar' AND args->>'tenantId' = $1::text`); n != 1 {
		t.Fatalf("disparos da automação = %d; quero 1", n)
	}
	if n := contar(`SELECT count(*) FROM entregas_webhook WHERE tenant_id = $1 AND evento = 'mensagem.recebida'`); n != 1 {
		t.Fatalf("entregas do webhook = %d; quero 1", n)
	}
}

// Spec 043-B: etiquetas, nota e troca de agente publicam no barramento na transação da mudança, só no tenant dela.
func TestEventos_EtiquetasNotaETrocaPublicam(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	e.receber(t, "whatsapp", "551192", "w1", base)
	conv := e.todas(t, Filtro{})[0].ID
	for _, lista := range [][]string{{"Urgente"}, {" Urgente "}, {"Urgente", "Cível"}} {
		if _, err := DefinirEtiquetas(t.Context(), pool, e.tenant, conv, lista); err != nil {
			t.Fatal(err)
		}
	}
	e.anotar(t, conv, "cliente antigo")
	if grudou, err := GrudarAgente(t.Context(), pool, e.tenant, conv, e.agenteCriado(t, "Trabalhista")); err != nil || !grudou {
		t.Fatalf("grudar = %v %v", grudou, err)
	}
	for range 2 { // a 2ª já não tem agente: nada muda, nada publica
		if err := TrocarAgente(t.Context(), pool, e.tenant, conv, "não é meu"); err != nil {
			t.Fatal(err)
		}
	}
	quero := map[string]int{AvisoEtiquetasDefinidas: 2, AvisoNotaCriada: 1, AvisoAgenteTrocado: 1}
	for nome, n := range quero {
		if got := testebanco.Eventos(t, pool, e.tenant, nome); got != n {
			t.Errorf("%s = %d, quero %d (a mesma lista não publica)", nome, got, n)
		}
		if got := testebanco.Eventos(t, pool, outro.tenant, nome); got != 0 {
			t.Errorf("%s vazou para outro tenant: %d", nome, got)
		}
	}
}
