package conversa

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Cenários da spec 003 cobertos aqui: 1, 3, 4, 10, 12, 14 e 15.

var base = time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)

type escritorio struct {
	pool   *pgxpool.Pool
	tenant pgtype.UUID
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	e := escritorio{pool: pool}
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&e.tenant); err != nil {
		t.Fatal(err)
	}
	return e
}

// receber grava uma mensagem de entrada do contato, criando contato e conversa se preciso.
func (e escritorio) receber(t *testing.T, canal, contato, idExterno string, em time.Time) {
	t.Helper()
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context()) //nolint:errcheck // depois do commit não faz nada
	var contatoID pgtype.UUID
	err = tx.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, $2, $3, 'Ana')
		ON CONFLICT (tenant_id, canal, id_externo) DO UPDATE SET nome = EXCLUDED.nome RETURNING id`,
		e.tenant, canal, contato).Scan(&contatoID)
	if err != nil {
		t.Fatal(err)
	}
	m := Mensagem{TenantID: e.tenant, ContatoID: contatoID, Canal: canal, IDExterno: idExterno,
		Tipo: "text", Previa: idExterno, Conteudo: []byte(`{}`), EnviadaEm: em}
	if err := RegistrarRecebida(t.Context(), tx, m); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (e escritorio) todas(t *testing.T, f Filtro) []Resumo {
	t.Helper()
	var todas []Resumo
	for {
		p, err := ListarConversas(t.Context(), e.pool, e.tenant, f)
		if err != nil {
			t.Fatal(err)
		}
		todas = append(todas, p.Conversas...)
		if p.Proximo == "" {
			return todas
		}
		f.Cursor = p.Proximo
	}
}

func TestListarConversas_OrdemECursorSemRepetir(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	for i := range 5 {
		e.receber(t, "whatsapp", fmt.Sprint("55119", i), fmt.Sprint("w", i), base.Add(time.Duration(i%3)*time.Minute))
	}
	e.receber(t, "instagram", "ig1", "i1", base.Add(time.Hour))
	todas := e.todas(t, Filtro{Limite: 2})
	if len(todas) != 6 {
		t.Fatalf("vieram %d conversas, quero 6", len(todas))
	}
	vistos := map[pgtype.UUID]bool{}
	for i, c := range todas {
		if vistos[c.ID] {
			t.Fatalf("conversa %v repetida entre páginas", c.ID)
		}
		vistos[c.ID] = true
		if i > 0 && c.UltimaMensagemEm.After(todas[i-1].UltimaMensagemEm) {
			t.Errorf("posição %d fora de ordem", i)
		}
	}
	if todas[0].Canal != "instagram" || todas[0].ContatoNome != "Ana" || todas[0].ContatoIDExterno != "ig1" {
		t.Errorf("primeira = %+v, quero a do Instagram com o contato", todas[0])
	}
	if so := e.todas(t, Filtro{Canal: "instagram"}); len(so) != 1 {
		t.Errorf("filtro instagram trouxe %d, quero 1", len(so))
	}
	if _, err := ListarConversas(t.Context(), e.pool, e.tenant, Filtro{Canal: "sms"}); !errors.Is(err, ErrFiltroInvalido) {
		t.Errorf("canal sms = %v, quero ErrFiltroInvalido", err)
	}
	if _, err := ListarConversas(t.Context(), e.pool, e.tenant, Filtro{Cursor: "adulterado"}); !errors.Is(err, ErrCursorInvalido) {
		t.Errorf("cursor adulterado = %v, quero ErrCursorInvalido", err)
	}
}

func TestCaixa_TenantBNaoVeOA(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551190", "w-a", base)
	conversaA := a.todas(t, Filtro{})[0].ID
	if l := b.todas(t, Filtro{}); len(l) != 0 {
		t.Errorf("B viu %d conversas do A", len(l))
	}
	p, err := ListarMensagens(t.Context(), pool, b.tenant, conversaA, "", 0)
	if err != nil || len(p.Mensagens) != 0 {
		t.Errorf("B leu mensagens do A: %d, %v", len(p.Mensagens), err)
	}
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context()) //nolint:errcheck // só leitura do resultado
	if _, err := MarcarLida(t.Context(), tx, b.tenant, conversaA, base); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B marcar lida do A = %v, quero ErrNaoEncontrada", err)
	}
}

func TestListarMensagens_CursorParaTras(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	for i := range 5 {
		e.receber(t, "whatsapp", "551190", fmt.Sprint("w", i), base.Add(time.Duration(i)*time.Second))
	}
	conversa := e.todas(t, Filtro{})[0].ID
	var ordem []string
	for cursor := Cursor(""); ; {
		p, err := ListarMensagens(t.Context(), e.pool, e.tenant, conversa, cursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		pagina := make([]string, 0, len(p.Mensagens))
		for _, m := range p.Mensagens {
			pagina = append(pagina, m.IDExterno)
		}
		ordem = append(pagina, ordem...)
		if cursor = p.Anterior; cursor == "" {
			break
		}
	}
	if fmt.Sprint(ordem) != "[w0 w1 w2 w3 w4]" {
		t.Errorf("histórico = %v, quero [w0 w1 w2 w3 w4]", ordem)
	}
}

func TestMarcarLida_RespeitaMensagemNova(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	e.receber(t, "whatsapp", "551190", "w2", base.Add(time.Minute))
	conversa := e.todas(t, Filtro{})[0].ID
	if n := e.marcar(t, conversa, base); n != 2 {
		t.Errorf("com mensagem depois do vistaAte, não lidas = %d, quero 2", n)
	}
	if n := e.marcar(t, conversa, base.Add(time.Minute)); n != 0 {
		t.Errorf("vista até a última, não lidas = %d, quero 0", n)
	}
	if n := e.marcar(t, conversa, base.Add(time.Minute)); n != 0 {
		t.Errorf("repetida, não lidas = %d, quero 0", n)
	}
}

func (e escritorio) marcar(t *testing.T, conversa pgtype.UUID, vistaAte time.Time) int32 {
	t.Helper()
	var n int32
	err := pgx.BeginFunc(t.Context(), e.pool, func(tx pgx.Tx) error {
		var err error
		n, err = MarcarLida(t.Context(), tx, e.tenant, conversa, vistaAte)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}
