package atendimento

import (
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"

	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func TestEtiquetaENota_PropoeSemGravarEExecutaDepois(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, "Alfa")
	ag := New(pool, &envioFalso{}, &automacoesFalsas{}, nil)
	r, res := perguntar(t, ag, e.quem, ProporEtiqueta.Nome, `{"contato":"Maria Alfa","adicionar":["urgente"]}`)
	if res.Erro || r.Acao == nil || r.Acao.Tipo != TipoEtiqueta || !strings.Contains(r.Acao.Resumo, "urgente") ||
		len(etiquetas(t, pool, e, e.aberta)) != 0 {
		t.Fatalf("proposta de etiqueta = %+v, %+v", r.Acao, res)
	}
	if _, err := ag.ExecutarAcao(t.Context(), e.quem, *r.Acao); err != nil || !slices.Equal(etiquetas(t, pool, e, e.aberta), []string{"urgente"}) {
		t.Fatalf("executar etiqueta: %v, %v", err, etiquetas(t, pool, e, e.aberta))
	}
	r, _ = perguntar(t, ag, e.quem, ProporNota.Nome, `{"conversaId":"`+e.aberta.String()+`","texto":"Cliente liga amanhã"}`)
	if ns, _ := conversa.ListarNotas(t.Context(), pool, e.quem.TenantID, e.aberta); r.Acao == nil || len(ns) != 0 {
		t.Fatalf("proposta de nota = %+v, notas = %d", r.Acao, len(ns))
	}
	if _, err := ag.ExecutarAcao(t.Context(), e.quem, *r.Acao); err != nil {
		t.Fatal(err)
	}
	if ns, _ := conversa.ListarNotas(t.Context(), pool, e.quem.TenantID, e.aberta); len(ns) != 1 || ns[0].Texto != "Cliente liga amanhã" {
		t.Errorf("notas = %+v", ns)
	}
	outro := novoEscritorio(t, pool, "Beta")
	if _, err := ag.ExecutarAcao(t.Context(), outro.quem, *r.Acao); !errors.Is(err, ErrRecusada) {
		t.Errorf("executar com outro tenant = %v", err)
	}
}

func TestMensagem_SoNaJanelaESoEnviaNoAceite(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, "Alfa")
	envio := &envioFalso{}
	ag := New(pool, envio, &automacoesFalsas{}, nil)
	r, res := perguntar(t, ag, e.quem, ProporMensagem.Nome, `{"contato":"João Alfa","texto":"Oi"}`)
	if !res.Erro || r.Acao != nil || !strings.Contains(res.Conteudo, "template") || len(envio.pedidos) != 0 {
		t.Fatalf("fora da janela = %+v, %+v", r.Acao, res)
	}
	r, res = perguntar(t, ag, e.quem, ProporMensagem.Nome, `{"contato":"Maria Alfa","texto":"Sua audiência é amanhã às 14h"}`)
	if res.Erro || r.Acao == nil || !strings.Contains(r.Acao.Resumo, "Sua audiência é amanhã às 14h") ||
		!strings.Contains(r.Acao.Resumo, "Maria Alfa") || len(envio.pedidos) != 0 {
		t.Fatalf("na janela = %+v, %+v", r.Acao, res)
	}
	if _, err := ag.ExecutarAcao(t.Context(), e.quem, *r.Acao); err != nil || len(envio.pedidos) != 1 ||
		envio.pedidos[0].ConversaID != e.aberta || envio.pedidos[0].Texto != "Sua audiência é amanhã às 14h" || !envio.pedidos[0].Chave.Valid {
		t.Errorf("executar mensagem: %v, %+v", err, envio.pedidos)
	}
}

func TestAutomacao_PapelSemPermissaoNaoPropoeNemExecuta(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, "Alfa")
	var id pgtype.UUID
	_ = id.Scan("0190a000-0000-7000-8000-000000000001")
	autos := &automacoesFalsas{regras: []automacao.Regra{{ID: id, Nome: "Boas-vindas"}}}
	ag := New(pool, &envioFalso{}, autos, nil)
	entrada := `{"automacaoId":"` + id.String() + `","ligar":true}`
	r, res := perguntar(t, ag, e.quem, ProporAutomacao.Nome, entrada)
	if !res.Erro || r.Acao != nil || strings.Contains(res.Conteudo, "admin") {
		t.Fatalf("atendente = %+v, %+v", r.Acao, res)
	}
	admin := e.quem
	admin.Papel = sessao.Admin
	r, _ = perguntar(t, ag, admin, ProporAutomacao.Nome, entrada)
	if r.Acao == nil || autos.regras[0].Ativa {
		t.Fatalf("admin = %+v", r.Acao)
	}
	if _, err := ag.ExecutarAcao(t.Context(), e.quem, *r.Acao); !errors.Is(err, equipe.SemPermissao{}) || autos.regras[0].Ativa {
		t.Errorf("atendente executando = %v", err)
	}
	if _, err := ag.ExecutarAcao(t.Context(), admin, *r.Acao); err != nil || !autos.regras[0].Ativa {
		t.Errorf("admin executando = %v", err)
	}
}
