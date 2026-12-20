package orquestrador

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
)

// Spec 063, Falhas: o que o áudio vira, sem chamar o provedor de verdade.

type transcritorFalso struct {
	r        transcricao.Resultado
	err      error
	chamadas int
}

func (f *transcritorFalso) Transcrever(context.Context, string, []byte) (transcricao.Resultado, error) {
	f.chamadas++
	return f.r, f.err
}

func TestOuvido_Ouvir(t *testing.T) {
	casos := []struct {
		nome      string
		estourado bool
		tr        transcritorFalso
		quer      chat.Escuta
		chamadas  int
	}{
		{"entendeu", false, transcritorFalso{r: transcricao.Resultado{Texto: "  quanto recebi?\n", CustoCentavos: 2}},
			chat.Escuta{Texto: "quanto recebi?"}, 1},
		{"vazio", false, transcritorFalso{r: transcricao.Resultado{Texto: " \n", CustoCentavos: 2}},
			chat.Escuta{Resposta: textoNaoEntendi, Motivo: motivoVazio}, 1},
		{"sem chave", false, transcritorFalso{err: transcricao.ErrSemChave},
			chat.Escuta{Resposta: textoNaoOuvi, Motivo: motivoIndisponivel}, 1},
		{"fora", false, transcritorFalso{err: context.DeadlineExceeded},
			chat.Escuta{Resposta: textoNaoOuvi, Motivo: motivoIndisponivel}, 1},
		{"teto", true, transcritorFalso{}, chat.Escuta{Resposta: textoSemLimite, Motivo: motivoTeto}, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var somado float64
			o := NovoOuvido(Teto{
				Estourado: func(context.Context, pgtype.UUID) bool { return c.estourado },
				Somar:     func(_ context.Context, _ pgtype.UUID, v float64) { somado += v },
			}, &c.tr)
			if got := o.Ouvir(t.Context(), pgtype.UUID{}, []byte("audio")); got.Texto != c.quer.Texto || got.Resposta != c.quer.Resposta || got.Motivo != c.quer.Motivo || c.tr.chamadas != c.chamadas {
				t.Fatalf("Ouvir = %+v (%d chamadas), quer %+v (%d)", got, c.tr.chamadas, c.quer, c.chamadas)
			}
			if somado != c.tr.r.CustoCentavos {
				t.Errorf("custo somado = %v, quer %v", somado, c.tr.r.CustoCentavos)
			}
		})
	}
}

func TestNormalizar(t *testing.T) {
	for entrada, quer := range map[string]string{" Confirma! ": "confirma", "CANCELA.": "cancela", "confírmo": "confirmo",
		"confirma a tarefa": "confirma a tarefa"} {
		if got := normalizar(entrada); got != quer {
			t.Errorf("normalizar(%q) = %q, quer %q", entrada, got, quer)
		}
	}
}
