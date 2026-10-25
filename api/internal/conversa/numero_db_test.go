package conversa

import (
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 012, item 13: cada número do escritório tem a sua conversa com o cliente.

// numero cadastra um número de WhatsApp com token no escritório; o primeiro criado é o padrão.
func (e escritorio) numero(t *testing.T) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash,
		verify_token_hash, token_cifrado) SELECT $1, 'waba', p, sha256(p::bytea), sha256(p::bytea), 'x'
		FROM (SELECT uuidv7()::text AS p) n RETURNING id`, e.tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// receberNoNumero grava a mensagem como o webhook do número faz: recebida e conferência de opt-out na mesma transação.
func (e escritorio) receberNoNumero(t *testing.T, contato, idExterno, texto string, numero pgtype.UUID) (nova bool) {
	t.Helper()
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context()) //nolint:errcheck // depois do commit não faz nada
	var contatoID pgtype.UUID
	err = tx.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, 'Ana')
		ON CONFLICT (tenant_id, canal, id_externo) DO UPDATE SET nome = EXCLUDED.nome RETURNING id`, e.tenant, contato).Scan(&contatoID)
	if err != nil {
		t.Fatal(err)
	}
	m := Mensagem{TenantID: e.tenant, ContatoID: contatoID, Canal: "whatsapp", IDExterno: idExterno, CanalWhatsappID: numero,
		Tipo: "text", Previa: texto, Conteudo: []byte(`{}`), EnviadaEm: time.Now()}
	mensagemID, nova, err := RegistrarRecebida(t.Context(), tx, m)
	if err != nil {
		t.Fatalf("registrar recebida: %v", err)
	}
	if nova {
		if err := TratarOptOut(t.Context(), tx, m, mensagemID, texto); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	return nova
}

// conversaDoNumero devolve a conversa do contato naquele número, com o atendimento e quantas mensagens tem.
func (e escritorio) conversaDoNumero(t *testing.T, contato string, numero pgtype.UUID) (id pgtype.UUID, atendimento string, mensagens int) {
	t.Helper()
	err := e.pool.QueryRow(t.Context(), `SELECT c.id, c.atendimento, (SELECT count(*) FROM mensagens m WHERE m.conversa_id = c.id)
		FROM conversas c JOIN contatos ct ON ct.id = c.contato_id
		WHERE c.tenant_id = $1 AND ct.id_externo = $2 AND c.canal_whatsapp_id IS NOT DISTINCT FROM $3`,
		e.tenant, contato, numero).Scan(&id, &atendimento, &mensagens)
	if err != nil {
		t.Fatalf("conversa de %s no número %v: %v", contato, numero, err)
	}
	return id, atendimento, mensagens
}

func (e escritorio) conversasDoContato(t *testing.T, contato string) (n int) {
	t.Helper()
	err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM conversas c JOIN contatos ct ON ct.id = c.contato_id
		WHERE c.tenant_id = $1 AND ct.id_externo = $2`, e.tenant, contato).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestNumero_MesmoClienteEmDoisNumerosSaoDuasConversas(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	um, dois := e.numero(t), e.numero(t)
	e.receberNoNumero(t, "5511900010", "w1", "oi, número um", um)
	e.receberNoNumero(t, "5511900010", "w2", "oi, número dois", dois)
	e.receberNoNumero(t, "5511900010", "w3", "de novo no um", um)
	if n := e.conversasDoContato(t, "5511900010"); n != 2 {
		t.Fatalf("conversas do cliente = %d, quero 2 (uma por número)", n)
	}
	if _, _, n := e.conversaDoNumero(t, "5511900010", um); n != 2 {
		t.Errorf("mensagens no número um = %d, quero 2", n)
	}
	if _, _, n := e.conversaDoNumero(t, "5511900010", dois); n != 1 {
		t.Errorf("mensagens no número dois = %d, quero 1", n)
	}
}

func TestNumero_ReentregaNaoDuplica(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	um, dois := e.numero(t), e.numero(t)
	e.receberNoNumero(t, "5511900011", "w1", "oi", um)
	e.receberNoNumero(t, "5511900011", "w2", "oi", dois)
	if e.receberNoNumero(t, "5511900011", "w1", "oi", um) || e.receberNoNumero(t, "5511900011", "w2", "oi", dois) {
		t.Error("reentrega gravou a mensagem de novo")
	}
	_, _, n1 := e.conversaDoNumero(t, "5511900011", um)
	_, _, n2 := e.conversaDoNumero(t, "5511900011", dois)
	if c := e.conversasDoContato(t, "5511900011"); c != 2 || n1 != 1 || n2 != 1 {
		t.Errorf("após reentrega: %d conversas, %d e %d mensagens; quero 2, 1 e 1", c, n1, n2)
	}
}

func TestNumero_RespostaSaiPeloNumeroDaConversa(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	um, dois := e.numero(t), e.numero(t)
	e.receberNoNumero(t, "5511900012", "w1", "oi no um", um)
	e.receberNoNumero(t, "5511900012", "w2", "oi no dois", dois)
	conversa, _, _ := e.conversaDoNumero(t, "5511900012", dois)
	ana := e.atendente(t, "Ana")
	if _, err := e.pool.Exec(t.Context(), `UPDATE conversas SET atendimento = 'humano', assumida_por = $3 WHERE tenant_id = $1 AND id = $2`,
		e.tenant, conversa, ana); err != nil {
		t.Fatal(err)
	}
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)
	if st, corpo := c.texto(t, "ana", conversa, novaChave(t, e), "resposta"); st != http.StatusCreated {
		t.Fatalf("responder = %d %v, quero 201", st, corpo)
	}
	if len(c.meta.envios) != 1 || c.meta.envios[0].CanalWhatsappID != dois {
		t.Errorf("envios = %+v, quero um só, pelo número dois", c.meta.envios)
	}
}

// O lead de formulário no WhatsApp nasce no número padrão; a resposta do cliente nesse número cai na mesma conversa.
func TestNumero_LeadDeFormularioNoWhatsappAbreConversa(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	padrao := e.numero(t)
	e.numero(t)
	var contatoID pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900013', 'Ana')
		RETURNING id`, e.tenant).Scan(&contatoID)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context()) //nolint:errcheck // depois do commit não faz nada
	id, err := IniciarLead(t.Context(), tx, e.tenant, contatoID, "whatsapp", "Quero falar de um processo", "Lead novo", "Site")
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	doPadrao, atendimento, _ := e.conversaDoNumero(t, "5511900013", padrao)
	if doPadrao != id || atendimento != "aguardando_humano" {
		t.Errorf("lead: conversa %v no padrão (quero %v), atendimento %s (quero aguardando_humano)", doPadrao, id, atendimento)
	}
	e.receberNoNumero(t, "5511900013", "w1", "oi", padrao)
	if n := e.conversasDoContato(t, "5511900013"); n != 1 {
		t.Errorf("conversas depois da resposta = %d, quero 1", n)
	}
}
