package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func init() {
	semeadoresDaBateria = append(semeadoresDaBateria, semearPrazosDaOperacao, semearPassosDaOperacao)
}

// semearPrazosDaOperacao grava três prazos depois do da Marta, que segue sendo o próximo: um da Lia e um do Rui no sábado da semana que vem e
// outro da Lia na semana seguinte. Quem responde vem da caixa: pasta ou cliente novo mudaria a carteira dos casos antigos.
func semearPrazosDaOperacao(t *testing.T, pool *pgxpool.Pool, p pessoasDaBateria) {
	t.Helper()
	segunda := comDatas("{segunda}", time.Now())
	for i, x := range []struct {
		dono   sessao.Identidade
		contra string
		dias   int
	}{{p.Lia, "Transportadora Exemplo Ltda", 5}, {p.Rui, "Locadora Exemplo Ltda", 5}, {p.Lia, "Seguradora Exemplo S.A.", 10}} {
		novoID(t, pool, `WITH c AS (INSERT INTO caixas_movimentacao (tenant_id, nome, email_origem, responsavel_id)
				VALUES ($1, $2, uuidv7()::text || '@exemplo.invalid', $3) RETURNING id),
			p AS (INSERT INTO processos (tenant_id, numero_cnj, ligado_por, area, parte_contraria) VALUES ($1, $4, 'ninguem', 'civel', $2) RETURNING id),
			m AS (INSERT INTO movimentacoes (tenant_id, processo_id, caixa_id, origem, recebido_em, data_movimento, texto, criado_por)
				SELECT $1, p.id, c.id, 'manual', now(), `+hojeSQL+`, 'Intimação', $3 FROM p, c RETURNING id)
			INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite, criado_por)
				SELECT $1, id, 15, true, $5::date + $6::int, $3 FROM m RETURNING id`,
			x.dono.TenantID, x.contra, x.dono.UsuarioID, fmt.Sprintf("080088%d3920268050001", i), segunda, x.dias)
	}
}

// semearPassosDaOperacao põe um checklist de passos numa tarefa que já existe e não é de cliente nenhum: falta fazer, mas não é documento.
func semearPassosDaOperacao(t *testing.T, pool *pgxpool.Pool, p pessoasDaBateria) {
	t.Helper()
	gravarTeste(t, pool, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem)
			SELECT tenant_id, id, 'Passos', 'a' FROM tarefas WHERE tenant_id = $1 AND descricao = 'Renovar o certificado digital do escritório' RETURNING tenant_id, id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem, feito_em) SELECT c.tenant_id, c.id, i.texto, i.ordem, i.feito FROM c,
			(VALUES ('Pagar a taxa da certificadora', 'a', now()), ('Marcar a videoconferência de validação', 'b', NULL)) i (texto, ordem, feito)`, p.Lia.TenantID)
}

// A semana que vem vai da segunda depois de hoje ao domingo dela, também quando hoje é segunda ou domingo.
func TestComDatas_SemanaQueVem(t *testing.T) {
	for hoje, quero := range map[string]string{
		"2026-12-30": "2026-12-30 2027-01-03 2027-01-04 2027-01-10", // quarta
		"2027-01-03": "2027-01-03 2027-01-10 2027-01-04 2027-01-10", // domingo: o {domingo} é sempre depois de hoje
		"2027-01-04": "2027-01-04 2027-01-10 2027-01-11 2027-01-17", // segunda
	} {
		dia, err := time.Parse(time.DateOnly, hoje)
		if err != nil {
			t.Fatal(err)
		}
		if s := comDatas("{hoje} {domingo} {segunda} {domingoQueVem}", dia); s != quero {
			t.Errorf("em %s = %q, quero %q", hoje, s, quero)
		}
	}
}
