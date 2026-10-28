package minutas

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Item 14 da spec 019: dado pessoal que sobra da tarja barra a geração antes de qualquer pedido à IA.

func TestGuardaBarraGeracaoSemChamarIA(t *testing.T) {
	const vazado = "réu de CPF 123.456.789-00, digitado errado"
	casos := []struct {
		nome, chave, motivo string
		preparar            func(t *testing.T, e ambiente) []pgtype.UUID
	}{
		{"documento", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c40", "confira o documento processo.pdf", func(t *testing.T, e ambiente) []pgtype.UUID {
			return []pgtype.UUID{e.documento(t, e.a, "pronto", vazado)}
		}},
		{"peça de estilo", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c41", "confira o documento das peças de estilo", func(t *testing.T, e ambiente) []pgtype.UUID {
			for range 3 {
				e.pecaEstilo(t, "Nestes termos, "+vazado)
			}
			return nil
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := novoAmbiente(t, redacao("Minuta")...)
			m := e.pedir(t, c.chave, c.preparar(t, e)...)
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
