package conversa

import (
	"errors"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 018, cenário 11: a mensagem reenviada não herda nada da tentativa que falhou, nem o id nem a hora.
func TestReenvio_TentativaAnteriorNaoDerrubaANova(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa := e.comIA(t, "5511900000201")
	q := db.New(e.pool)
	m, err := q.InserirEnviandoDaIA(t.Context(), db.InserirEnviandoDaIAParams{TenantID: e.tenant, ConversaID: conversa,
		Tipo: "text", Conteudo: []byte(`{"text":{"body":"primeira"}}`), ChaveIdempotencia: novaChave(t, e)})
	if err != nil {
		t.Fatal(err)
	}
	falhaDaPrimeira := db.AvancarStatusParams{Status: "falhou", TenantID: e.tenant, Canal: "whatsapp", IDExterno: "wamid.antes"}
	mudou(t, "1ª enviada", 1)(q.MarcarEnviada(t.Context(), db.MarcarEnviadaParams{IDExterno: "wamid.antes", TenantID: e.tenant, ID: m.ID}))
	mudou(t, "1ª falhou", 1)(q.AvancarStatus(t.Context(), falhaDaPrimeira))
	if _, err := e.pool.Exec(t.Context(), `UPDATE mensagens SET criada_em = now() - interval '10 minutes' WHERE id = $1`, m.ID); err != nil {
		t.Fatal(err)
	}
	mudou(t, "retomar", 1)(q.RetomarFalhou(t.Context(), db.RetomarFalhouParams{
		Conteudo: []byte(`{"text":{"body":"segunda"}}`), TenantID: e.tenant, ID: m.ID}))
	mudou(t, "aviso atrasado da 1ª", 0)(q.AvancarStatus(t.Context(), falhaDaPrimeira))
	if _, err := FalharPresas(t.Context(), e.pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	mudou(t, "2ª enviada", 1)(q.MarcarEnviada(t.Context(), db.MarcarEnviadaParams{IDExterno: "wamid.depois", TenantID: e.tenant, ID: m.ID}))
	var texto, status string
	if err := e.pool.QueryRow(t.Context(), `SELECT conteudo->'text'->>'body', status FROM mensagens WHERE id = $1`, m.ID).Scan(&texto, &status); err != nil {
		t.Fatal(err)
	}
	if texto != "segunda" || status != "enviada" {
		t.Errorf("mensagem = %q %s, quero a segunda enviada", texto, status)
	}
}

// Spec 068: a equipe no celular nas últimas 24 h barra o envio da IA na hora de gravar, sem olhar outro escritório.
func TestEnviarDoAgente_EquipeNoCelularNaoSai(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	para := func(e escritorio) error {
		conversa := e.comIA(t, "5511900000202")
		if _, err := pool.Exec(t.Context(), `UPDATE conversas SET canal = 'evolution', janela_aberta_ate = NULL WHERE id = $1`, conversa); err != nil {
			t.Fatal(err)
		}
		m := New(pool, nil)
		m.RotasEnvio(nil, map[string]Enviador{"evolution": &metaFalsa{}})
		_, err := m.EnviarDoAgente(t.Context(), PedidoDoAgente{Tenant: e.tenant, Conversa: conversa, Chave: novaChave(t, e), Texto: "oi"})
		return err
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO evolution_uso_celular (tenant_id, telefone, usado_em) VALUES ($1, '551100000202', now())`, a.tenant); err != nil {
		t.Fatal(err)
	}
	if err := para(a); !errors.Is(err, ErrEquipeNoCelular) {
		t.Errorf("com a equipe no celular = %v, quero ErrEquipeNoCelular", err)
	}
	if err := para(b); err != nil {
		t.Errorf("outro escritório foi barrado: %v", err)
	}
}
