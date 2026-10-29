package minutas

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Item 14 da spec 019: dado pessoal que sobra da tarja barra a geração antes de qualquer pedido à IA.

// vazado é um CPF com dígito errado: a tarja não o reconhece e a guarda tem de barrar.
const vazado = "réu de CPF 123.456.789-00, digitado errado"

// guardaCaso prepara o vazamento: docs antes do pedido, ajustar depois dele (modelo, molde).
type guardaCaso struct {
	nome, chave, motivo string
	docs                func(t *testing.T, e ambiente) []pgtype.UUID
	ajustar             func(t *testing.T, e ambiente, minutaID string)
}

func TestGuardaBarraGeracaoSemChamarIA(t *testing.T) {
	casos := []guardaCaso{
		{nome: "documento", chave: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c40", motivo: "confira o documento processo.pdf",
			docs: func(t *testing.T, e ambiente) []pgtype.UUID {
				return []pgtype.UUID{e.documento(t, e.a, "pronto", vazado)}
			}},
		{nome: "peça de estilo", chave: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c41", motivo: "confira as peças de estilo",
			docs: func(t *testing.T, e ambiente) []pgtype.UUID {
				for range 3 {
					e.pecaEstilo(t, "Nestes termos, "+vazado)
				}
				return nil
			}},
		{nome: "modelo", chave: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c42", motivo: "confira o modelo Inicial",
			ajustar: func(t *testing.T, e ambiente, id string) {
				e.exec(t, "UPDATE minutas SET modelo_id = $1 WHERE id = $2", e.modelo(t, "DOS FATOS\n"+vazado, "curta"), id)
			}},
		{nome: "habilidade", chave: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c43", motivo: "confira as orientações",
			docs: func(t *testing.T, e ambiente) []pgtype.UUID {
				e.exec(t, `INSERT INTO habilidades_minuta (tenant_id, nome, texto) VALUES ($1, 'Tom', $2)`, e.a.tenant, vazado)
				return nil
			}},
		{nome: "molde do lote", chave: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c44", motivo: "confira o molde do lote", ajustar: moldeVazado},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := novoAmbiente(t, redacao("Minuta")...)
			var docs []pgtype.UUID
			if c.docs != nil {
				docs = c.docs(t, e)
			}
			m := e.pedir(t, c.chave, docs...)
			if c.ajustar != nil {
				c.ajustar(t, e, m.ID)
			}
			e.gerar(t, m.ID)
			f := e.ver(t, m.ID)
			if f.Estado != EstadoFalhou || !strings.Contains(f.MotivoFalha, "sobrou dado pessoal no texto; "+c.motivo) {
				t.Errorf("minuta = %s, motivo %q", f.Estado, f.MotivoFalha)
			}
			if n := len(e.falso.Pedidos()); n != 0 {
				t.Errorf("a IA recebeu %d pedidos", n)
			}
		})
	}
}

// moldeVazado põe a minuta num lote cujo molde aprovado traz o CPF que a tarja não reconhece.
func moldeVazado(t *testing.T, e ambiente, minutaID string) {
	t.Helper()
	c1 := e.uuid(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900000002', 'Ana Lima') RETURNING id`, e.a.tenant)
	lote := e.uuid(t, `INSERT INTO lotes_minuta (tenant_id, titulo, contato_ids, estado, chave_idempotencia, criado_por)
		VALUES ($1, 'Lote', ARRAY[$2::uuid, $3::uuid], 'gerando', uuidv7(), $4) RETURNING id`, e.a.tenant, c1, e.a.contato, e.a.usuario)
	molde := e.uuid(t, `INSERT INTO minutas (tenant_id, contato_id, titulo, estado, chave_idempotencia, versao_atual, lote_id)
		VALUES ($1, $2, 'Lote', 'pronta', uuidv7(), 1, $3) RETURNING id`, e.a.tenant, c1, lote)
	e.exec(t, `INSERT INTO versoes_minuta (tenant_id, minuta_id, numero, conteudo) VALUES ($1, $2, 1, $3)`, e.a.tenant, molde,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"`+vazado+`"}]}]}`)
	e.exec(t, "UPDATE lotes_minuta SET molde_minuta_id = $1 WHERE id = $2", molde, lote)
	e.exec(t, "UPDATE minutas SET lote_id = $1 WHERE id = $2", lote, minutaID)
}
