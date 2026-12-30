package analise

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Nos painéis, prazo é de tarefa: o de processo da semana vai ao lado, com o dia até onde se leu, e a regra diz o que se conta.
func TestResponderEquipe_PrazoDeProcessoAoLadoDosPaineis(t *testing.T) {
	pool := testebanco.Pool(t)
	hoje := processo.HojeSP(time.Now())
	quem := sessao.Identidade{Papel: sessao.Admin}
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING tenant_id, id),
		p AS (INSERT INTO processos (tenant_id, numero_cnj) SELECT id, '50012341720234047100' FROM t RETURNING id),
		m AS (INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
			SELECT u.tenant_id, p.id, 'manual', now(), '2026-03-01', 'Intimação', u.id FROM u, p, generate_series(1, 2) RETURNING tenant_id, id),
		z AS (INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
			SELECT tenant_id, id, 15, false, $1::date + CASE row_number() OVER () WHEN 1 THEN 2 ELSE 20 END FROM m)
		SELECT tenant_id, id FROM u`, hoje).Scan(&quem.TenantID, &quem.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	nomes, doDia := usuario.New(pool).Nomes, iateste.Novo(iateste.Texto("Dia tranquilo."))
	resumo := &painel.Resumidor{Banco: pool, Nomes: nomes, Modelo: doDia, TemChave: func(context.Context) bool { return true },
		Teto: func(context.Context, sessao.Identidade) bool { return false }, Somar: func(context.Context, sessao.Identidade, float64) {}}
	com := []string{VerPainelJuridico.Nome, VerPainelSemana.Nome, LerResumoDoDia.Nome}
	var cs []ia.Chamada
	for _, nome := range append(com, VerPainelEmpresarial.Nome) {
		cs = append(cs, ia.Chamada{ID: nome, Nome: nome, Entrada: json.RawMessage(`{}`)})
	}
	f := iateste.Novo(iateste.Chamadas(cs...), iateste.Texto("Um prazo de processo."))
	if _, err := New(pool, nomes, resumo, nil, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "tenho prazo esta semana?"}}}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	for i, res := range ms[len(ms)-1].Resultados {
		var v struct {
			Regra            string
			Painel           map[string]any
			PrazosDeProcesso *struct {
				LidoAte                string
				Total                  int
				ProximoDepoisDeLidoAte struct{ FaltamDias int }
				Prazos                 []struct{ FaltamDias int }
			}
		}
		if err := json.Unmarshal([]byte(iateste.Dentro(res.Conteudo)), &v); err != nil || res.Erro || v.Regra == "" || len(v.Painel) == 0 {
			t.Fatalf("%s = %+v, %v", res.ChamadaID, res, err)
		}
		ps := v.PrazosDeProcesso
		if i == len(com) {
			if ps != nil {
				t.Errorf("o empresarial não fala de prazo: %+v", ps)
			}
			continue
		}
		if ps == nil || ps.Total != 1 || ps.Prazos[0].FaltamDias != 2 || ps.ProximoDepoisDeLidoAte.FaltamDias != 20 || ps.LidoAte != hoje.AddDate(0, 0, 7).Format("02/01/2006") {
			t.Errorf("%s: prazos de processo = %+v", res.ChamadaID, ps)
		}
	}
	if txt := doDia.Pedidos()[0].Mensagens[0].Texto; !strings.Contains(txt, "tarefas com prazo fatal") {
		t.Errorf("pedido do resumo = %q", txt)
	}
}
