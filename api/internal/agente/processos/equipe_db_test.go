package processos

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 063 contra o Postgres: a conversa do Processos lê só o tenant de quem pergunta e a proposta não grava.

// perguntarEquipe roda uma chamada de ferramenta e devolve a resposta e o que a ferramenta deu ao modelo.
func perguntarEquipe(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, nome, entrada string) (equipe.Resposta, ia.Resultado) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
	r, err := NovaEquipe(pool, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return r, ms[len(ms)-1].Resultados[0]
}

// comPrazo dá ao escritório um prazo em aberto e devolve o número do processo e o id do prazo.
func comPrazo(t *testing.T, pool *pgxpool.Pool, e escritorio) (string, pgtype.UUID) {
	t.Helper()
	var numero string
	var prazo pgtype.UUID
	scan(t, pool, `SELECT numero_cnj FROM processos WHERE id = $1`, []any{e.processo}, &numero)
	scan(t, pool, `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
		VALUES ($1, $2, 5, false, current_date + 5) RETURNING id`, []any{e.tenant, e.movimentacao}, &prazo)
	return numero, prazo
}

func cumprido(t *testing.T, pool *pgxpool.Pool, prazo pgtype.UUID) bool {
	t.Helper()
	var ok bool
	scan(t, pool, `SELECT cumprido_em IS NOT NULL FROM prazos WHERE id = $1`, []any{prazo}, &ok)
	return ok
}

func TestEquipe_LeituraSoDoTenantDeQuemPergunta(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	numA, _ := comPrazo(t, pool, a)
	numB, _ := comPrazo(t, pool, b)
	quemA := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}

	_, res := perguntarEquipe(t, pool, quemA, BuscarProcessos.Nome, `{"busca":"`+numA+`"}`)
	if res.Erro || !strings.Contains(res.Conteudo, "/processos?aberto="+a.processo.String()) {
		t.Errorf("buscar o próprio = %+v", res)
	}
	_, res = perguntarEquipe(t, pool, quemA, BuscarProcessos.Nome, `{"busca":"`+numB+`"}`)
	if res.Erro || strings.Contains(res.Conteudo, b.processo.String()) {
		t.Errorf("buscar o de outro escritório = %+v", res)
	}
	_, res = perguntarEquipe(t, pool, quemA, VerProcessoDaEquipe.Nome, `{"processo":"`+numB+`"}`)
	if !res.Erro || res.Conteudo != naoAchou {
		t.Errorf("ver o de outro escritório = %+v", res)
	}
	_, res = perguntarEquipe(t, pool, quemA, LerPrazosEmAberto.Nome, `{}`)
	if res.Erro || !strings.Contains(res.Conteudo, a.processo.String()) || strings.Contains(res.Conteudo, b.processo.String()) {
		t.Errorf("prazos = %+v", res)
	}
}

func TestEquipe_PropostaNaoGravaEExecutarGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	numA, prazo := comPrazo(t, pool, a)
	quemA := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}

	r, res := perguntarEquipe(t, pool, quemA, ProporConcluirPrazo.Nome, `{"processo":"`+numA+`"}`)
	if res.Erro || r.Acao == nil || r.Acao.Tipo != AcaoConcluirPrazo || !strings.Contains(r.Acao.Resumo, "cumprido") {
		t.Fatalf("proposta = %+v, %+v", r.Acao, res)
	}
	if cumprido(t, pool, prazo) {
		t.Fatal("a proposta gravou")
	}
	quemB := sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Admin}
	if _, err := NovaEquipe(pool, nil).ExecutarAcao(t.Context(), quemB, *r.Acao); err == nil || cumprido(t, pool, prazo) {
		t.Fatalf("outro escritório executou: %v", err)
	}
	txt, err := NovaEquipe(pool, nil).ExecutarAcao(t.Context(), quemA, *r.Acao)
	if err != nil || !cumprido(t, pool, prazo) || !strings.Contains(txt, "cumprido") {
		t.Fatalf("executar = %q, %v", txt, err)
	}
	if _, err := NovaEquipe(pool, nil).ExecutarAcao(t.Context(), quemA, equipe.Acao{Tipo: "processos.outra"}); err == nil {
		t.Error("tipo desconhecido executou")
	}
}

func TestEquipe_PapelSemPermissaoNemPropoeNemExecuta(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	numA, prazo := comPrazo(t, pool, a)
	sem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: "visitante"}

	r, res := perguntarEquipe(t, pool, sem, ProporConcluirPrazo.Nome, `{"processo":"`+numA+`"}`)
	if r.Acao != nil || !res.Erro || res.Conteudo != semPermissao {
		t.Fatalf("sem permissão = %+v, %+v", r.Acao, res)
	}
	dados, _ := json.Marshal(dadosConcluir{ProcessoID: a.processo, PrazoID: prazo})
	_, err := NovaEquipe(pool, nil).ExecutarAcao(t.Context(), sem, equipe.Acao{Tipo: AcaoConcluirPrazo, Dados: dados})
	if !errors.Is(err, ErrSemPermissao) || cumprido(t, pool, prazo) {
		t.Fatalf("executar sem permissão = %v", err)
	}
}

// Spec 109, item 12: a data final sai do cálculo do sistema; sem a data da comunicação, a ferramenta diz o que falta.
func TestEquipe_CalcularPrazo(t *testing.T) {
	_, res := perguntarEquipe(t, nil, sessao.Identidade{Papel: sessao.Atendente}, CalcularPrazo.Nome,
		`{"data":"2026-03-02","forma":"djen_publicacao","dias":15,"emDiasUteis":true,"beneficio":"nenhum"}`)
	if res.Erro || !strings.Contains(res.Conteudo, `"vencimento":"2026-03-23"`) {
		t.Errorf("prazo = %+v", res)
	}
	_, res = perguntarEquipe(t, nil, sessao.Identidade{Papel: sessao.Atendente}, CalcularPrazo.Nome,
		`{"data":"","forma":"djen_publicacao","dias":15,"emDiasUteis":true,"beneficio":"nenhum"}`)
	if !res.Erro || !strings.Contains(res.Conteudo, "data") {
		t.Errorf("sem data = %+v", res)
	}
}
