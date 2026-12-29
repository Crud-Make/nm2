package email

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type caixaFalsa struct{ consulta string }

func (c *caixaFalsa) Buscar(_ context.Context, q string, _ int) ([]gmail.Resumo, bool, error) {
	c.consulta = q
	return []gmail.Resumo{{ID: "1", Assunto: "Intimação"}}, true, nil
}

func (c *caixaFalsa) Mensagem(context.Context, string) (microsoft.Email, error) {
	return microsoft.Email{Texto: strings.Repeat("a", maxTexto+10)}, nil
}

func TestSemGmail(t *testing.T) {
	a := New(func(context.Context, pgtype.UUID) (Caixa, error) { return nil, ErrDesconectado }, nil)
	r, err := a.ResponderEquipe(context.Background(), equipe.Pedido{Quem: sessao.Identidade{Papel: sessao.Admin}})
	if err != nil || r.Texto != SemGmail {
		t.Fatalf("got %q, %v", r.Texto, err)
	}
}

func TestFerramentas(t *testing.T) {
	cx := &caixaFalsa{}
	r := chamar(context.Background(), cx, pgtype.UUID{}, ia.Chamada{Nome: ListarEmails.Nome, Entrada: []byte(`{"consulta":"is:unread"}`)})
	if r.Erro || cx.consulta != "is:unread" || !strings.Contains(r.Conteudo, "Intimação") || !strings.Contains(r.Conteudo, `"temMais":true`) {
		t.Fatalf("listar: %+v", r)
	}
	r = chamar(context.Background(), cx, pgtype.UUID{}, ia.Chamada{Nome: LerEmail.Nome, Entrada: []byte(`{"id":"1"}`)})
	if r.Erro || !strings.Contains(r.Conteudo, "[texto cortado]") {
		t.Fatalf("ler: %.100s", r.Conteudo)
	}
}

// A caixa do Gmail é de quem a conecta (processo.RotasGmail, só admin): os outros não a leem pelo Caco e ela nem abre.
func TestSoQuemAdministraLeACaixa(t *testing.T) {
	for _, papel := range []sessao.Papel{"", sessao.Atendente, sessao.Gestor} {
		var negadas []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { negadas = append(negadas, r) })
		a := New(func(context.Context, pgtype.UUID) (Caixa, error) {
			t.Errorf("papel %q abriu a caixa", papel)
			return nil, ErrDesconectado
		}, nil)
		r, err := a.ResponderEquipe(ctx, equipe.Pedido{Quem: sessao.Identidade{Papel: papel}})
		if err != nil || r.Texto == "" || r.Texto == SemGmail {
			t.Errorf("papel %q: resposta = %q, %v; quer o aviso de sem acesso", papel, r.Texto, err)
		}
		if len(negadas) != 1 || negadas[0].Resultado != equipe.ResultadoNegada || negadas[0].Motivo != equipe.MotivoSemAcesso {
			t.Errorf("papel %q: registro = %+v, quer negada por falta de acesso", papel, negadas)
		}
	}
}
