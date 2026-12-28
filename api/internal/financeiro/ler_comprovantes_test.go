package financeiro

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// modeloFalso é o provedor de IA nos testes: devolve a resposta fixa e conta as chamadas.
type modeloFalso struct {
	texto    string
	err      error
	chamadas int
}

func (f *modeloFalso) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	f.chamadas++
	if len(p.Mensagens) != 1 || len(p.Mensagens[0].Imagens) != 1 {
		return ia.Resposta{}, ia.ErrIndisponivel
	}
	return ia.Resposta{Texto: f.texto}, f.err
}

// arquivosFalsos entrega um PNG mínimo para qualquer mídia.
type arquivosFalsos struct{}

func (arquivosFalsos) Ler(_, _ pgtype.UUID, _ int64) ([]byte, error) {
	return []byte("\x89PNG\r\n\x1a\n"), nil
}

func leitorFalso(m mesa, modelo *modeloFalso, temChave bool) *LeitorDeComprovantes {
	return NewLeitorDeComprovantes(m.pool, LeituraIA{
		Modelo:   modelo,
		TemChave: func(context.Context) bool { return temChave },
		// O job varre todos os escritórios; os de fora do teste (resíduo de rodadas anteriores ou de outro pacote
		// no mesmo banco) contam como estourados e ficam de fora, para o teste ver só as imagens que criou.
		Estourado: func(_ context.Context, tenant pgtype.UUID) bool {
			return tenant != m.tenant["a"] && tenant != m.tenant["b"]
		},
		Somar:    func(context.Context, pgtype.UUID, float64) {},
		Arquivos: arquivosFalsos{},
	})
}

// imagemRecebida grava uma mensagem de entrada com imagem disponível do contato do escritório.
func (m mesa) imagemRecebida(t *testing.T, escritorio string) pgtype.UUID {
	t.Helper()
	tenant := m.tenant[escritorio]
	conv := m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		VALUES ($1, $2, 'whatsapp', now()) ON CONFLICT ON CONSTRAINT conversas_tenant_id_contato_id_canal_numero_key DO UPDATE SET canal = EXCLUDED.canal
		RETURNING id`, tenant, m.contato[escritorio])
	msg := m.inserir(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'entrada', 'image', '{}', 'recebida', now()) RETURNING id`, tenant, conv)
	m.inserir(t, `INSERT INTO midias (tenant_id, mensagem_id, mime, tamanho, sha256, estado)
		VALUES ($1, $2, 'image/png', 8, 'x', 'disponivel') RETURNING id`, tenant, msg)
	return msg
}

func (m mesa) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Itens 23 e 24: a imagem lida vira comprovante 'novo' do escritório dela, uma vez só; nada é baixado.
func TestLerComprovantes_GravaNovoUmaVezPorTenant(t *testing.T) {
	m := novaMesa(t)
	msgA, msgB := m.imagemRecebida(t, "a"), m.imagemRecebida(t, "b")
	modelo := &modeloFalso{texto: "```json\n" + `{"eh_comprovante":true,"valor":1200.5,"pago_em":"2026-10-30","banco":"Banco X","pagador":"Maria","confianca":"alta"}` + "\n```"}
	w := leitorFalso(m, modelo, true)
	for range 2 {
		if err := w.Work(t.Context(), nil); err != nil {
			t.Fatal(err)
		}
	}
	if modelo.chamadas != 2 {
		t.Fatalf("chamadas = %d, quer 2 (uma por imagem, sem reler)", modelo.chamadas)
	}
	for e, msg := range map[string]pgtype.UUID{"a": msgA, "b": msgB} {
		n := m.contar(t, `SELECT count(*) FROM comprovantes WHERE tenant_id = $1 AND mensagem_id = $2 AND situacao = 'novo'
			AND valor_centavos = 120050 AND pago_em = '2026-10-30' AND contato_id = $3 AND parcela_id IS NULL`, m.tenant[e], msg, m.contato[e])
		if n != 1 {
			t.Fatalf("escritório %s: comprovantes = %d", e, n)
		}
	}
}

// Sem chave da IA o job não chama o provedor, não marca nada e não falha.
func TestLerComprovantes_SemChaveNaoLe(t *testing.T) {
	m := novaMesa(t)
	m.imagemRecebida(t, "a")
	modelo := &modeloFalso{texto: `{"eh_comprovante":false}`}
	if err := leitorFalso(m, modelo, false).Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if modelo.chamadas != 0 || m.contar(t, `SELECT count(*) FROM leituras_comprovante WHERE tenant_id = $1`, m.tenant["a"]) != 0 {
		t.Fatalf("sem chave leu: chamadas %d", modelo.chamadas)
	}
}

// Provedor fora do ar para a rodada sem marcar: a imagem volta na próxima.
func TestLerComprovantes_ProvedorForaNaoMarca(t *testing.T) {
	m := novaMesa(t)
	m.imagemRecebida(t, "a")
	if err := leitorFalso(m, &modeloFalso{err: ia.ErrIndisponivel}, true).Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if n := m.contar(t, `SELECT count(*) FROM leituras_comprovante WHERE tenant_id = $1`, m.tenant["a"]); n != 0 {
		t.Fatalf("marcou %d com o provedor fora", n)
	}
}

// Item 23: nunca chutar; valor ilegível fica nulo com o motivo, confiança inválida cai em média.
func TestLerResposta(t *testing.T) {
	l, ok := lerResposta(`{"eh_comprovante":true,"valor":null,"pago_em":"30/10","confianca":"certeza"}`)
	if !ok || l.resultado != lidaComprovante || l.valor.Valid || l.pagoEm.Valid || l.confianca != "media" {
		t.Fatalf("leitura = %+v %v", l, ok)
	}
	if p := l.paraGravar(db.ImagensParaLerRow{}); p.Motivo.String != motivoSemValor {
		t.Fatalf("motivo = %q", p.Motivo.String)
	}
	if l, ok := lerResposta(`{"eh_comprovante":false}`); !ok || l.resultado != lidaNaoComprovante {
		t.Fatalf("não comprovante = %+v", l)
	}
	if _, ok := lerResposta("não sei"); ok {
		t.Fatal("texto sem JSON passou")
	}
}
