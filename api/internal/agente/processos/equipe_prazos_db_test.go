package processos

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// venceEm lança no processo do escritório uma intimação já lida com prazo de 15 dias úteis que vence hoje mais dias.
func venceEm(t *testing.T, pool *pgxpool.Pool, e escritorio, dias int) {
	t.Helper()
	var id pgtype.UUID
	scan(t, pool, `WITH m AS (INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
			VALUES ($1, $2, 'manual', now(), '2026-03-01', 'Intimação', $3) RETURNING tenant_id, id),
		l AS (INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente)
			SELECT tenant_id, id, 'lida', 'intimacao', 'Contestação', 'x' FROM m)
		INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite) SELECT tenant_id, id, 15, false, $4 FROM m RETURNING id`,
		[]any{e.tenant, e.processo, e.usuario, processo.HojeSP(time.Now()).AddDate(0, 0, dias)}, &id)
}

func ler1(t *testing.T, r ia.Resultado, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(iateste.Dentro(r.Conteudo)), v); err != nil || r.Erro {
		t.Fatalf("%+v: %v", r, err)
	}
}

// Com muito vencido em aberto, o que vence amanhã vem, com quanto falta, e as contagens dizem o que a lista cortou.
func TestEquipe_VencidosNaoEscondemOPrazoDeAmanha(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	venceEm(t, pool, a, 1)
	for i := range prazosPorGrupo + 1 {
		venceEm(t, pool, a, -1-i)
	}
	var v struct {
		Total, Vencidos int
		TemMais         bool
		Prazos          []struct {
			FaltamDias                                     int
			DataLimite, Vencimento, PrazoConcedido, Resumo string
		}
	}
	_, res := perguntarEquipe(t, pool, quem, LerPrazosEmAberto.Nome, `{}`)
	ler1(t, res, &v)
	if v.Total != prazosPorGrupo+2 || v.Vencidos != prazosPorGrupo+1 || !v.TemMais || len(v.Prazos) != prazosPorGrupo+1 {
		t.Fatalf("contagens = %+v", v)
	}
	amanha := data(processo.HojeSP(time.Now()).AddDate(0, 0, 1))
	if p := v.Prazos[0]; p.FaltamDias != 1 || p.DataLimite != amanha || p.PrazoConcedido != "15 dias úteis" || p.Resumo != "Contestação" {
		t.Errorf("primeiro = %+v, quero o de amanhã", p)
	}
	if p := v.Prazos[1]; p.FaltamDias != -1-prazosPorGrupo || !strings.HasPrefix(p.Vencimento, "venceu há 13 dia") {
		t.Errorf("segundo = %+v, quero o vencido mais antigo", p)
	}
	if strings.Contains(res.Conteudo, `"dias"`) {
		t.Error("o tamanho do prazo voltou como dias")
	}
	r := relatorio{em: time.Now()}
	vz := &vez{e: NovaEquipe(pool, nil)}
	vz.p.Quem = quem
	if err := vz.daOperacao(t.Context(), &r, nil); err != nil {
		t.Fatal(err)
	}
	if quero := "Prazos em aberto (13 já vencidos): 14 (" + amanha; !strings.HasPrefix(r.dados[0], quero) {
		t.Errorf("relatório = %q, quero %q", r.dados[0], quero)
	}
}

// A página da tela vem na ordem do cadastro: o mais parado, cadastrado primeiro, ficava de fora sem ninguém saber.
func TestEquipe_ParadosEBuscaDizemQueHaMais(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, false) // parado há 60 dias
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	if _, err := pool.Exec(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj, parte_contraria, criado_em)
		SELECT $1, '9' || lpad(g::text, 19, '0'), 'Banco Alfa', now() - interval '40 days' FROM generate_series(1, 31) g`, a.tenant); err != nil {
		t.Fatal(err)
	}
	type achados struct {
		Total     int
		TemMais   bool
		Processos []struct{ DiasParado int }
	}
	var ps, muitos, um achados
	_, res := perguntarEquipe(t, pool, quem, ListarParados.Nome, `{}`)
	ler1(t, res, &ps)
	if ps.Total != 32 || !ps.TemMais || len(ps.Processos) != maxParados || ps.Processos[0].DiasParado != 60 || ps.Processos[1].DiasParado != 40 {
		t.Errorf("parados = %+v", ps)
	}
	_, res = perguntarEquipe(t, pool, quem, BuscarProcessos.Nome, `{"busca":"Banco Alfa"}`)
	ler1(t, res, &muitos)
	_, res = perguntarEquipe(t, pool, quem, BuscarProcessos.Nome, `{"busca":"90000000000000000007"}`)
	ler1(t, res, &um)
	if !muitos.TemMais || len(muitos.Processos) != 30 || um.TemMais || len(um.Processos) != 1 {
		t.Errorf("busca: muitos = %d, há mais = %v; um = %+v", len(muitos.Processos), muitos.TemMais, um)
	}
}
