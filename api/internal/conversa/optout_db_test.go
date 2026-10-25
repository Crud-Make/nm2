package conversa

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Cenários da spec 008: 1 a 3 e 8 (entrada), 5 e 6 (envio), 9 (outro escritório).

// receberTexto grava a mensagem como o webhook faz: recebida e depois a conferência de opt-out, na mesma transação.
func (e escritorio) receberTexto(t *testing.T, contato, idExterno, texto string) pgtype.UUID {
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
	m := Mensagem{TenantID: e.tenant, ContatoID: contatoID, Canal: "whatsapp", IDExterno: idExterno,
		Tipo: "text", Previa: texto, Conteudo: []byte(`{}`), EnviadaEm: time.Now()}
	mensagemID, nova, err := RegistrarRecebida(t.Context(), tx, m)
	if err != nil || !nova {
		t.Fatalf("registrar recebida: nova=%v err=%v", nova, err)
	}
	if err := TratarOptOut(t.Context(), tx, m, mensagemID, texto); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	return contatoID
}

func (e escritorio) linhasDeBloqueio(t *testing.T, contato pgtype.UUID, motivo string) (n int) {
	t.Helper()
	err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM bloqueios_contato WHERE tenant_id = $1 AND contato_id = $2 AND motivo = $3`,
		e.tenant, contato, motivo).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEntrada_PedidoClaroBloqueiaECadaPedidoFicaRegistrado(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	contato := e.receberTexto(t, "5511900001", "w1", "tem como parar a dor?")
	if c := e.todas(t, Filtro{})[0]; c.ClienteBloqueado || c.Atendimento != "ia" {
		t.Fatalf("frase parecida: bloqueado=%v atendimento=%s, quero livre e com a IA", c.ClienteBloqueado, c.Atendimento)
	}
	e.receberTexto(t, "5511900001", "w2", "PARAR")
	e.receberTexto(t, "5511900001", "w3", "pare de me mandar mensagem")
	c := e.todas(t, Filtro{})[0]
	if !c.ClienteBloqueado {
		t.Error("pedido claro deveria bloquear")
	}
	if n := e.linhasDeBloqueio(t, contato, "pediu_para_parar"); n != 2 {
		t.Errorf("auditoria = %d linhas, quero 2 (cada pedido, mesmo já bloqueado)", n)
	}
	ver, err := VerConversa(t.Context(), e.pool, e.tenant, c.ID)
	if err != nil || !ver.ClienteBloqueado {
		t.Errorf("ver conversa: bloqueado=%v err=%v", ver.ClienteBloqueado, err)
	}
}

func TestEntrada_PedidoProvavelSoPassaAoHumano(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	contato := e.receberTexto(t, "5511900002", "w1", "me deixa em paz")
	c := e.todas(t, Filtro{})[0]
	if c.ClienteBloqueado || c.Atendimento != "aguardando_humano" || c.Motivo != MotivoPodePedirParaParar {
		t.Errorf("provável: bloqueado=%v atendimento=%s motivo=%q", c.ClienteBloqueado, c.Atendimento, c.Motivo)
	}
	if n := e.linhasDeBloqueio(t, contato, "pediu_para_parar"); n != 0 {
		t.Errorf("provável não registra bloqueio, achei %d", n)
	}
}

func TestEnviarTexto_BloqueadoPedeConfirmacao(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	contato := e.receberTexto(t, "5511900003", "w1", "sair")
	conversa := e.todas(t, Filtro{})[0].ID
	e.passarAoHumano(t, conversa)
	ana := e.atendente(t, "Ana")
	if _, err := e.pool.Exec(t.Context(), `UPDATE conversas SET atendimento = 'humano', assumida_por = $3 WHERE tenant_id = $1 AND id = $2`,
		e.tenant, conversa, ana); err != nil {
		t.Fatal(err)
	}
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)

	if st, _ := c.texto(t, "", conversa, novaChave(t, e), "oi"); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, corpo := c.texto(t, "ana", conversa, novaChave(t, e), "oi"); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "não receber") {
		t.Errorf("bloqueado sem confirmar = %d %v, quero 409", st, corpo)
	}
	if c.meta.quantos() != 0 {
		t.Errorf("a Meta foi chamada %d vezes para quem pediu para parar", c.meta.quantos())
	}
	corpo := []byte(`{"texto":"oi","chaveIdempotencia":"` + novaChave(t, e).String() + `","confirmarBloqueado":true}`)
	if st, resp := c.postar(t, "ana", "/v1/conversas/"+conversa.String()+"/mensagens", "application/json", corpo); st != http.StatusCreated {
		t.Fatalf("confirmado = %d %v, quero 201", st, resp)
	}
	if n := e.linhasDeBloqueio(t, contato, "envio_confirmado"); n != 1 || c.meta.quantos() != 1 {
		t.Errorf("confirmado: %d registros e %d envios, quero 1 e 1", n, c.meta.quantos())
	}
}

// Spec 012, item 13: o pedido provável num número passa ao humano só a conversa daquele número.
func TestEntrada_PedidoProvavelSoPassaAConversaDoNumero(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	um, dois := e.numero(t), e.numero(t)
	e.receberNoNumero(t, "5511900004", "w1", "oi", um)
	e.receberNoNumero(t, "5511900004", "w2", "me deixa em paz", dois)
	conversaDois, atendimento, _ := e.conversaDoNumero(t, "5511900004", dois)
	if atendimento != "aguardando_humano" {
		t.Errorf("conversa do número dois = %s, quero aguardando_humano", atendimento)
	}
	conversaUm, atendimento, _ := e.conversaDoNumero(t, "5511900004", um)
	if atendimento != "ia" {
		t.Errorf("conversa do número um = %s, quero ia (o pedido foi no outro número)", atendimento)
	}
	// A Central abre o aviso só da conversa que passou ao humano (spec 013, item 13).
	if n := e.avisosAbertos(t, "conversa_aguardando", conversaDois); n != 1 {
		t.Errorf("avisos da conversa do número dois = %d, quero 1", n)
	}
	if n := e.avisosAbertos(t, "conversa_aguardando", conversaUm); n != 0 {
		t.Errorf("avisos da conversa do número um = %d, quero 0", n)
	}
}
