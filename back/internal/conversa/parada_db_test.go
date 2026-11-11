package conversa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Critérios da spec 015 cobertos aqui: 1, 2, 3, 6, 7, 8, 9, 10, 11 e 12, o risco do processo de outro tenant
// e o cabeçalho da conversa com a mesma janela;
// a rota fica no caixa_rotas_test.

// conversaVazia cria contato e conversa sem mensagem; devolve a conversa e o contato.
func (e escritorio) conversaVazia(t *testing.T, contato string) (conversa, contatoID pgtype.UUID) {
	t.Helper()
	err := e.pool.QueryRow(t.Context(), `WITH ct AS (
			INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, 'Ana') RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		SELECT $1, ct.id, 'whatsapp', now() FROM ct RETURNING id, contato_id`, e.tenant, contato).Scan(&conversa, &contatoID)
	if err != nil {
		t.Fatal(err)
	}
	return conversa, contatoID
}

// mensagem grava uma mensagem de texto enviada há `idade`.
func (e escritorio) mensagem(t *testing.T, conversa pgtype.UUID, direcao, status string, idade time.Duration) {
	t.Helper()
	_, err := e.pool.Exec(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		VALUES ($1, $2, 'whatsapp', gen_random_uuid()::text, $3, 'text', '{}', $4, now() - $5::interval)`,
		e.tenant, conversa, direcao, status, idade.String())
	if err != nil {
		t.Fatal(err)
	}
}

// parada cria uma conversa com uma só mensagem real, de `direcao`, há `idade`.
func (e escritorio) parada(t *testing.T, contato, direcao string, idade time.Duration) pgtype.UUID {
	t.Helper()
	c, _ := e.conversaVazia(t, contato)
	status := map[string]string{"entrada": "recebida", "saida": "entregue"}[direcao]
	e.mensagem(t, c, direcao, status, idade)
	return c
}

func (e escritorio) processo(t *testing.T, contato pgtype.UUID, cnj string) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) VALUES ($1, $2, $3, 'equipe')`,
		e.tenant, cnj, contato); err != nil {
		t.Fatal(err)
	}
}

// reuniao marca uma reunião de uma hora que termina em `fim`.
func (e escritorio) reuniao(t *testing.T, conversa pgtype.UUID, fim time.Time) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
		VALUES ($1, $2, gen_random_uuid()::text, $3, $4, 'usuario', gen_random_uuid())`,
		e.tenant, conversa, fim.Add(-time.Hour), fim); err != nil {
		t.Fatal(err)
	}
}

// porContato indexa a lista pelo id externo do contato.
func porContato(rs []Resumo) map[string]Resumo {
	m := make(map[string]Resumo, len(rs))
	for _, r := range rs {
		m[r.ContatoIDExterno] = r
	}
	return m
}

func (e escritorio) contagem(t *testing.T, f Filtro) Contagem {
	t.Helper()
	c, err := ContarConversas(t.Context(), e.pool, e.tenant, f)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParada_LeadOuClientePeloProcesso(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.parada(t, "lead", "entrada", time.Hour)
	_, contato := e.conversaVazia(t, "cliente")
	if got := porContato(e.todas(t, Filtro{}))["cliente"].TipoContato; got != TipoLead {
		t.Fatalf("contato sem processo = %q, quero lead (item 2)", got)
	}
	e.processo(t, contato, "00000000000000000001")
	lista := porContato(e.todas(t, Filtro{}))
	if lista["cliente"].TipoContato != TipoCliente || lista["lead"].TipoContato != TipoLead {
		t.Errorf("depois do processo: %+v, quero cliente e lead (itens 1 e 3)", lista)
	}
	for tipo, quero := range map[string]string{TipoCliente: "cliente", TipoLead: "lead"} {
		f := Filtro{Tipo: tipo}
		if l := e.todas(t, f); len(l) != 1 || l[0].ContatoIDExterno != quero || e.contagem(t, f).Todas != 1 {
			t.Errorf("filtro %s = %+v, quero só %s e contagem 1", tipo, l, quero)
		}
	}
	if _, err := ListarConversas(t.Context(), e.pool, e.tenant, Filtro{Tipo: "socio"}); !errors.Is(err, ErrFiltroInvalido) {
		t.Errorf("tipo inválido: %v, quero ErrFiltroInvalido", err)
	}
}

func TestParada_ProcessoDeOutroTenantNaoVira(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	_, contato := e.conversaVazia(t, "meu")
	e.parada(t, "meu-parado", "entrada", 30*time.Hour)
	// A FK (tenant_id, contato_id) da 0060 já recusa no banco o processo do outro tenant com este contato.
	if _, err := pool.Exec(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por)
		VALUES ($1, '00000000000000000002', $2, 'equipe')`, outro.tenant, contato); err == nil {
		t.Fatal("processo do outro tenant ligado a este contato devia ser recusado")
	}
	outro.parada(t, "dele", "entrada", 30*time.Hour)
	if got := porContato(e.todas(t, Filtro{}))["meu"].TipoContato; got != TipoLead {
		t.Errorf("processo do outro tenant deixou o contato como %q, quero lead", got)
	}
	for _, f := range []Filtro{{Tipo: TipoCliente}, {Tipo: TipoLead}, {Parada: true}} {
		for _, r := range e.todas(t, f) {
			if r.ContatoIDExterno == "dele" {
				t.Errorf("filtro %+v trouxe conversa do outro tenant", f)
			}
		}
	}
	if n := len(e.todas(t, Filtro{Tipo: TipoCliente})); n != 0 {
		t.Errorf("filtro cliente = %d, quero 0", n)
	}
	if l := outro.todas(t, Filtro{Parada: true}); len(l) != 1 || l[0].ContatoIDExterno != "dele" {
		t.Errorf("outro tenant nas paradas = %+v, quero só a dele", l)
	}
}

func TestParada_FaixasVezEConversaVazia(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.parada(t, "em-dia", "entrada", 10*time.Hour)
	e.parada(t, "risco", "entrada", 30*time.Hour)
	e.parada(t, "critica", "saida", 80*time.Hour)
	e.conversaVazia(t, "vazia")
	falhou := e.parada(t, "falhou", "entrada", 30*time.Hour)
	e.mensagem(t, falhou, "saida", "falhou", time.Hour)
	lista := porContato(e.todas(t, Filtro{}))
	for contato, quero := range map[string]*Parada{
		"em-dia":  nil,
		"vazia":   nil,
		"risco":   {Faixa: FaixaEmRisco, Vez: VezEscritorio, Motivo: MotivoSilencio},
		"critica": {Faixa: FaixaCritica, Vez: VezCliente, Motivo: MotivoSilencio},
		"falhou":  {Faixa: FaixaEmRisco, Vez: VezEscritorio, Motivo: MotivoSilencio},
	} {
		conferirParada(t, contato, lista[contato].Parada, quero)
	}
	desde := lista["risco"].Parada.Desde
	if d := time.Since(desde) - 30*time.Hour; d < -time.Minute || d > time.Minute {
		t.Errorf("desde = %v, quero a última mensagem real, há 30 h (item 6)", desde)
	}
}

func TestParada_ReuniaoProtegeOuFicaSemRetorno(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.reuniao(t, e.parada(t, "futura", "entrada", 100*time.Hour), time.Now().Add(2*time.Hour))
	fim := time.Now().Add(-30 * time.Hour).Truncate(time.Microsecond)
	e.reuniao(t, e.parada(t, "sem-retorno", "saida", 100*time.Hour), fim)
	depois := e.parada(t, "com-retorno", "entrada", 100*time.Hour)
	e.reuniao(t, depois, time.Now().Add(-50*time.Hour))
	e.mensagem(t, depois, "entrada", "recebida", 40*time.Hour)
	lista := porContato(e.todas(t, Filtro{}))
	conferirParada(t, "futura", lista["futura"].Parada, nil)
	conferirParada(t, "sem-retorno", lista["sem-retorno"].Parada,
		&Parada{Faixa: FaixaCritica, Vez: VezEscritorio, Motivo: MotivoReuniaoSemRetorno})
	if p := lista["sem-retorno"].Parada; p != nil && !p.Desde.Equal(fim) {
		t.Errorf("desde = %v, quero o fim da reunião %v", p.Desde, fim)
	}
	conferirParada(t, "com-retorno", lista["com-retorno"].Parada,
		&Parada{Faixa: FaixaEmRisco, Vez: VezEscritorio, Motivo: MotivoSilencio})
}

func TestParada_FiltroOrdenaPaginaEConta(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	e.parada(t, "risco-30", "entrada", 30*time.Hour)
	e.parada(t, "critica-80", "entrada", 80*time.Hour)
	e.parada(t, "risco-50", "saida", 50*time.Hour)
	e.parada(t, "critica-100", "saida", 100*time.Hour)
	e.parada(t, "em-dia", "entrada", time.Hour)
	outro.parada(t, "de-outro", "entrada", 90*time.Hour)

	f := Filtro{Parada: true, Limite: 1}
	var ordem []string
	for _, r := range e.todas(t, f) {
		ordem = append(ordem, r.ContatoIDExterno)
	}
	quero := []string{"critica-100", "critica-80", "risco-50", "risco-30"}
	if len(ordem) != len(quero) {
		t.Fatalf("paradas = %v, quero %v (item 10)", ordem, quero)
	}
	for i := range quero {
		if ordem[i] != quero[i] {
			t.Fatalf("paradas = %v, quero %v (item 10)", ordem, quero)
		}
	}
	if c := e.contagem(t, f); c.Todas != 4 {
		t.Errorf("contagem das paradas = %d, quero 4 como a lista", c.Todas)
	}
	if n := len(e.todas(t, Filtro{Parada: true, Aba: AbaFila})); n != 0 || e.contagem(t, f).Fila != 0 {
		t.Errorf("paradas na aba Fila = %d, quero 0: nenhuma passou ao humano", n)
	}
	if n := len(outro.todas(t, f)); n != 1 || outro.contagem(t, f).Todas != 1 {
		t.Errorf("outro tenant viu %d paradas, quero só a dele", n)
	}
	if _, err := ListarConversas(t.Context(), e.pool, e.tenant, Filtro{Parada: true, Cursor: novoCursor(time.Now(), pgtype.UUID{})}); !errors.Is(err, ErrCursorInvalido) {
		t.Errorf("cursor da lista comum nas paradas: %v, quero ErrCursorInvalido", err)
	}
}

func conferirParada(t *testing.T, contato string, got, quero *Parada) {
	t.Helper()
	if quero == nil || got == nil {
		if got != quero {
			t.Errorf("%s: parada = %+v, quero %+v", contato, got, quero)
		}
		return
	}
	if got.Faixa != quero.Faixa || got.Vez != quero.Vez || got.Motivo != quero.Motivo {
		t.Errorf("%s: parada = %+v, quero %+v", contato, *got, *quero)
	}
}

// O cabeçalho da conversa (VerConversa) usa a mesma janela da lista: conversa em dia não sai crítica.
func TestParada_CabecalhoUsaAMesmaJanela(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	emDia := e.parada(t, "em-dia", "entrada", 10*time.Hour)
	risco := e.parada(t, "risco", "entrada", 30*time.Hour)
	for contato, caso := range map[string]struct {
		id    pgtype.UUID
		quero *Parada
	}{
		"em-dia": {emDia, nil},
		"risco":  {risco, &Parada{Faixa: FaixaEmRisco, Vez: VezEscritorio, Motivo: MotivoSilencio}},
	} {
		c, err := VerConversa(t.Context(), e.pool, e.tenant, caso.id)
		if err != nil {
			t.Fatalf("ver %s: %v", contato, err)
		}
		conferirParada(t, contato, c.Parada, caso.quero)
	}
}
