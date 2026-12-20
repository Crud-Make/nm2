package registros

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Eval com o provedor de verdade (spec 094, Fase 2, item 8), no padrão de legislacao_eval_test.go: só com a chave de
// teste em NM_EVAL_CACO_CHAVE e um TEST_DATABASE_URL de teste (scripts/eval-caco-registros.sh); fora do CI comum.
// O relatório vai para NM_EVAL_RELATORIO (caminho absoluto fora do repositório) ou só para o log.
const (
	envChaveEvalCaco = "NM_EVAL_CACO_CHAVE"
	envRelatorio     = "NM_EVAL_RELATORIO"
)

type chaveFixaCaco string

func (c chaveFixaCaco) Chave(context.Context) string { return string(c) }
func (chaveFixaCaco) Resultado(int)                  {}

// resultadoEval é uma linha do relatório.
type resultadoEval struct {
	p                perguntaEval
	numero           int
	quem             string
	esperada, obtida string
	falhas           []string
	uso              ia.Uso
}

// preparavel é o modelo falso: fica sabendo a pergunta antes de cada turno.
type preparavel interface{ preparar(p perguntaEval) }

// avaliarCaco roda o roteiro inteiro e confere cada resposta contra o módulo.
func avaliarCaco(t *testing.T, a *ambiente, m ia.Modelo) []resultadoEval {
	t.Helper()
	out := make([]resultadoEval, 0, len(perguntasEval))
	for i, p := range perguntasEval {
		quem, nome := a.atendente, "atendente"
		if p.admin {
			quem, nome = a.admin, "admin"
		}
		if f, ok := m.(preparavel); ok {
			f.preparar(p)
		}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		r := resultadoEval{p: p, numero: i + 1, quem: nome}
		var v *verdade
		if p.consulta != nil {
			x := a.verdadeDe(t, quem, *p.consulta, p.listar)
			v = &x
		}
		r.esperada = esperadaDe(v, p)
		resp, err := New(a.m, m).ResponderEquipe(ctx, equipe.Pedido{Quem: quem,
			Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		if err != nil {
			r.falhas = []string{"erro: " + err.Error()}
		} else {
			r.obtida, r.uso = resp.Texto, resp.Uso
			r.falhas = conferirEval(t, a, quem, p, resp.Texto, rs)
		}
		out = append(out, r)
	}
	return out
}

func TestEvalCacoRegistrosComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalCaco)
	if chave == "" {
		t.Skipf("eval do Caco (registros) só com %s (custo de IA, fora do CI comum)", envChaveEvalCaco)
	}
	a := novoAmbiente(t)
	rs := avaliarCaco(t, a, ia.NovoAnthropic(chaveFixaCaco(chave), &http.Client{}))
	gravarRelatorio(t, os.Getenv(envRelatorio), relatorio(rs))
	if n := len(falhasDe(rs)); n > 0 {
		t.Errorf("%d de %d respostas fora da regra (ver o relatório)", n, len(rs))
	}
}
