package conversa

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 018, cenários 5, 6, 7, 11, 19 e 24 do lado da conversa, e o isolamento entre escritórios.

// comIA abre uma conversa com a IA e a janela aberta: a primeira mensagem do cliente acabou de chegar.
func (e escritorio) comIA(t *testing.T, contato string) pgtype.UUID {
	t.Helper()
	e.receber(t, "whatsapp", contato, "w-"+contato, time.Now().Add(-time.Minute))
	for _, c := range e.todas(t, Filtro{}) {
		if c.ContatoIDExterno == contato {
			return c.ID
		}
	}
	t.Fatalf("conversa de %s não achada", contato)
	return pgtype.UUID{}
}

// gravar põe uma mensagem na conversa direto no banco, como o webhook ou o envio deixariam.
func (e escritorio) gravar(t *testing.T, conversa pgtype.UUID, direcao, autor, tipo, conteudo string, em time.Time) {
	t.Helper()
	_, err := e.pool.Exec(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo,
		conteudo, status, enviada_em, autor) VALUES ($1, $2, 'whatsapp', uuidv7()::text, $3, $4, $5, 'enviada', $6, NULLIF($7, ''))`,
		e.tenant, conversa, direcao, tipo, []byte(conteudo), em, autor)
	if err != nil {
		t.Fatal(err)
	}
}

// anotar grava uma nota da equipe na conversa.
func (e escritorio) anotar(t *testing.T, conversa pgtype.UUID, texto string) {
	t.Helper()
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context()) //nolint:errcheck // depois do commit não faz nada
	if _, err := CriarNota(t.Context(), tx, e.tenant, conversa, e.atendente(t, "Ana"), texto); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestContextoDoAgente_MensagensEmOrdemMidiaPeloNomeENotas(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970001")
	numero := e.numero(t)
	e.noNumero(t, conversa, numero)
	agora := time.Now()
	e.gravar(t, conversa, "saida", "ia", "text", `{"text":{"body":"Bom dia"}}`, agora.Add(-30*time.Second))
	e.gravar(t, conversa, "entrada", "cliente", "audio", `{}`, agora.Add(-10*time.Second))
	e.anotar(t, conversa, "cliente antigo")

	c, err := ContextoDoAgente(t.Context(), pool, e.tenant, conversa)
	if err != nil {
		t.Fatal(err)
	}
	conferirCabecalho(t, c)
	if len(c.Mensagens) != 3 || c.Mensagens[1].Texto != "Bom dia" || c.Mensagens[1].Autor != "ia" || c.Mensagens[2].Texto != "[áudio]" || c.Mensagens[2].Tipo != "audio" {
		t.Errorf("mensagens = %+v, quero a mais antiga primeiro e o áudio pelo nome", c.Mensagens)
	}
	if !c.UltimaEntradaID.Valid || c.UltimaEntradaEm.Before(agora.Add(-11*time.Second)) {
		t.Errorf("última entrada = %v em %v, quero o áudio", c.UltimaEntradaID, c.UltimaEntradaEm)
	}
	if _, err := ContextoDoAgente(t.Context(), pool, outro.tenant, conversa); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório leu o contexto: %v", err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE canais_whatsapp SET caiu_em = now() WHERE id = $1`, numero); err != nil {
		t.Fatal(err)
	}
	if c, err := ContextoDoAgente(t.Context(), pool, e.tenant, conversa); err != nil || !c.CanalCaiu {
		t.Errorf("número desconectado = %v, %v; quero CanalCaiu", c.CanalCaiu, err)
	}
}

// conferirCabecalho: conversa nova com a IA, janela aberta, sem resumo e com a nota da equipe.
func conferirCabecalho(t *testing.T, c Contexto) {
	t.Helper()
	if c.Atendimento != "ia" || c.Canal != "whatsapp" || !c.JanelaAberta || c.Bloqueado || c.CanalCaiu || c.ContatoNome != "Ana" {
		t.Errorf("cabeçalho = %+v", c)
	}
	if !slices.Equal(c.Notas, []string{"cliente antigo"}) || c.Resumo != "" || c.Compromissos == nil || len(c.Compromissos) != 0 {
		t.Errorf("notas %v, resumo %q, compromissos %v", c.Notas, c.Resumo, c.Compromissos)
	}
}

func TestResumo_GravaLeEIsolaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970002")
	if r, err := VerResumo(t.Context(), pool, e.tenant, conversa); err != nil || r.Resumo != "" || len(r.Compromissos) != 0 || !r.Em.IsZero() {
		t.Fatalf("antes do primeiro turno = %+v, %v; quero vazio", r, err)
	}
	if err := GravarResumo(t.Context(), pool, outro.tenant, conversa, "invadido", nil); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório gravou o resumo: %v", err)
	}
	if err := GravarResumo(t.Context(), pool, e.tenant, conversa, "Quer revisar a aposentadoria", []string{"enviar CNIS até sexta"}); err != nil {
		t.Fatal(err)
	}
	r, err := VerResumo(t.Context(), pool, e.tenant, conversa)
	if err != nil || r.Resumo != "Quer revisar a aposentadoria" || !slices.Equal(r.Compromissos, []string{"enviar CNIS até sexta"}) || r.Em.IsZero() {
		t.Errorf("resumo = %+v, %v", r, err)
	}
	if _, err := VerResumo(t.Context(), pool, outro.tenant, conversa); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório leu o resumo: %v", err)
	}
}

func TestUltimasSaidasEEntradaDepois(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970003")
	agora := time.Now()
	e.gravar(t, conversa, "saida", "ia", "text", `{"text":{"body":"primeira"}}`, agora.Add(-20*time.Second))
	e.gravar(t, conversa, "saida", "humano", "text", `{"text":{"body":"segunda"}}`, agora.Add(-10*time.Second))
	saidas, err := UltimasSaidas(t.Context(), pool, e.tenant, conversa)
	if err != nil || !slices.Equal(saidas, []string{"segunda", "primeira"}) {
		t.Errorf("últimas saídas = %v, %v; quero a mais nova primeiro", saidas, err)
	}
	if saidas, _ := UltimasSaidas(t.Context(), pool, outro.tenant, conversa); len(saidas) != 0 {
		t.Errorf("outro escritório leu as saídas: %v", saidas)
	}
	if depois, err := EntradaDepois(t.Context(), pool, e.tenant, conversa, agora.Add(-5*time.Second)); err != nil || depois {
		t.Errorf("sem entrada nova = %v, %v", depois, err)
	}
	e.gravar(t, conversa, "entrada", "cliente", "text", `{"text":{"body":"e aí?"}}`, agora)
	if depois, err := EntradaDepois(t.Context(), pool, e.tenant, conversa, agora.Add(-5*time.Second)); err != nil || !depois {
		t.Errorf("com entrada nova = %v, %v", depois, err)
	}
	if depois, _ := EntradaDepois(t.Context(), pool, outro.tenant, conversa, agora.Add(-5*time.Second)); depois {
		t.Error("outro escritório viu a entrada")
	}
}

// digitadorFalso é a Meta falsa que também mostra "digitando".
type digitadorFalso struct {
	metaFalsa
	wamids []string
}

func (d *digitadorFalso) Digitando(_ context.Context, _, _ pgtype.UUID, wamid string) error {
	d.wamids = append(d.wamids, wamid)
	return nil
}

func TestMostrarDigitando_PelaUltimaEntradaSoNoCanalQueTem(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970004")
	c, err := ContextoDoAgente(t.Context(), pool, e.tenant, conversa)
	if err != nil {
		t.Fatal(err)
	}
	d := &digitadorFalso{}
	m := novoEnvioDeTeste(t, e)
	m.modulo.enviadores = map[string]Enviador{"whatsapp": d, "instagram": &metaFalsa{}}
	if err := m.modulo.MostrarDigitando(t.Context(), e.tenant, c); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.wamids, []string{"w-5511970004"}) {
		t.Errorf("digitando em %v, quero o wamid da última entrada", d.wamids)
	}
	m.modulo.enviadores = map[string]Enviador{"whatsapp": &metaFalsa{}}
	if err := m.modulo.MostrarDigitando(t.Context(), e.tenant, c); err != nil {
		t.Errorf("canal sem digitando = %v, quero nada a fazer", err)
	}
	m.modulo.enviadores = map[string]Enviador{"whatsapp": d}
	if err := m.modulo.MostrarDigitando(t.Context(), e.tenant, Contexto{Canal: "whatsapp"}); err != nil || len(d.wamids) != 1 {
		t.Errorf("sem entrada = %v, %d chamadas; quero nada a fazer", err, len(d.wamids))
	}
}

func TestEnviarDoAgente_AutorIAUmaVezPorChaveESoComAIA(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970005")
	c := novoEnvioDeTeste(t, e)
	chave := novaChave(t, e)
	p := PedidoDoAgente{Tenant: e.tenant, Conversa: conversa, Chave: chave, Texto: "Olá, sou do escritório"}
	item, err := c.modulo.EnviarDoAgente(t.Context(), p)
	if err != nil || item.Autor != "ia" || item.EnviadaPor.Valid || item.Status != "enviada" {
		t.Fatalf("envio = %+v, %v; quero enviada, autor ia, sem usuário", item, err)
	}
	if repetido, err := c.modulo.EnviarDoAgente(t.Context(), p); err != nil || repetido.ID != item.ID || c.meta.quantos() != 1 {
		t.Errorf("mesma chave = %v, %v, %d envios; quero o mesmo item e 1 envio", repetido.ID, err, c.meta.quantos())
	}
	outro := novoEscritorio(t, pool)
	if _, err := c.modulo.EnviarDoAgente(t.Context(), PedidoDoAgente{Tenant: outro.tenant, Conversa: conversa, Chave: novaChave(t, e), Texto: "x"}); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório = %v, quero ErrNaoEncontrada", err)
	}
	e.fecharJanela(t, conversa)
	p.Chave = novaChave(t, e)
	if _, err := c.modulo.EnviarDoAgente(t.Context(), p); !errors.Is(err, ErrJanelaFechada) {
		t.Errorf("janela fechada = %v", err)
	}
	e.passarAoHumano(t, conversa)
	p.Chave = novaChave(t, e)
	if _, err := c.modulo.EnviarDoAgente(t.Context(), p); !errors.Is(err, ErrNaoEstaComIA) {
		t.Errorf("conversa com humano = %v, quero ErrNaoEstaComIA", err)
	}
	if c.meta.quantos() != 1 {
		t.Errorf("%d envios à Meta, quero só o primeiro", c.meta.quantos())
	}
}

func TestEnviarDoAgente_ClienteBloqueadoNaoRecebe(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970006")
	if _, err := pool.Exec(t.Context(), `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu_para_parar' WHERE tenant_id = $1`, e.tenant); err != nil {
		t.Fatal(err)
	}
	c := novoEnvioDeTeste(t, e)
	p := PedidoDoAgente{Tenant: e.tenant, Conversa: conversa, Chave: novaChave(t, e), Texto: "oi"}
	if _, err := c.modulo.EnviarDoAgente(t.Context(), p); !errors.Is(err, contato.ErrBloqueado) || c.meta.quantos() != 0 {
		t.Errorf("bloqueado = %v, %d envios; quero ErrBloqueado e nada enviado", err, c.meta.quantos())
	}
}
