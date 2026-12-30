package analise

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 116, item 22: a consulta que só trouxe um cliente grava o ID dele, no chat e na voz, que corta a lista; a de vários, a que
// trouxe item sem cliente e a que não achou nada não gravam ninguém.
func TestVerOperacao_AlvoNoRegistro(t *testing.T) {
	pool := testebanco.Pool(t)
	quem := sessao.Identidade{Papel: sessao.Admin}
	var jandira pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO clientes (tenant_id, nome) SELECT tenant_id, n FROM u, unnest(ARRAY['Jandira Umbuzeiro', 'Ivo Juazeiro']) n RETURNING tenant_id, id, nome),
		b AS (INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem, status) SELECT tenant_id, id, 'Básica', 'RG', 1, 'pendente' FROM c),
		p AS (INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao) SELECT tenant_id, id, 'outro', 'Assinar' FROM c),
		a AS (INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, criado_por)
			SELECT c.tenant_id, c.id, 'una', now() + interval '3 days', u.id FROM c JOIN u ON u.tenant_id = c.tenant_id),
		ta AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, responsavel_id, prazo, prioridade)
			SELECT c.tenant_id, c.id, repeat('Montar o pedido ', 9) || g, 'pessoa', u.id, now() - interval '2 days', 'alta'
			FROM c JOIN u ON u.tenant_id = c.tenant_id, generate_series(1, 9) g RETURNING tenant_id, id),
		s AS (INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, prazo) SELECT tenant_id, 'Comprar caixas', 'pessoa', id, now() - interval '9 days' FROM u),
		k AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) SELECT tenant_id, id, 'Documentos', 'a' FROM ta RETURNING tenant_id, id),
		i AS (INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT tenant_id, id, repeat('Laudo ', 25) || g, g::text FROM k, generate_series(1, 5) g)
		SELECT u.tenant_id, u.id, c.id FROM u JOIN c ON c.nome LIKE 'Jandira%'`).Scan(&quem.TenantID, &quem.UsuarioID, &jandira)
	if err != nil {
		t.Fatal(err)
	}
	usuarios := usuario.New(pool)
	a := New(pool, usuarios.Nomes, nil, nil, nil).ComOperacao(&painel.Operador{Banco: pool, Equipe: usuarios.Equipe})
	gravar := orquestrador.GravarRegistro(pool)
	ctx := equipe.ComRegistro(t.Context(), func(ctx context.Context, r equipe.Registro) { gravar(ctx, quem, r) })
	dela := "cliente " + jandira.String()
	for entrada, quer := range map[string]string{
		`{"assunto":"documentos","termo":"jandira"}`: dela, `{"assunto":"pendencias","termo":"jandira"}`: dela, `{"assunto":"audiencias","termo":"jandira"}`: dela,
		`{"assunto":"atrasadas","termo":"jandira"}`: dela, `{"assunto":"carteira","termo":"jandira"}`: dela, `{"assunto":"responsavel","termo":"jandira"}`: dela,
		`{"assunto":"prazos","termo":"jandira"}`: dela,
		`{"assunto":"documentos"}`:               "", `{"assunto":"pendencias"}`: "", `{"assunto":"responsavel","termo":"montar"}`: "",
		`{"assunto":"atrasadas"}`: "", `{"assunto":"atrasadas","termo":"caixas"}`: "", `{"assunto":"documentos","termo":"zuleica"}`: "",
	} {
		c := ia.Chamada{Nome: VerOperacao.Nome, Entrada: json.RawMessage(entrada)}
		for onde, ler := range map[string]func() ia.Resultado{
			"chat": func() ia.Resultado { return a.verOperacao(ctx, c, equipe.Pedido{Quem: quem, Agora: time.Now()}, nil) },
			"voz":  func() ia.Resultado { r, _ := a.ExecutarLeitura(ctx, quem, c.Nome, c.Entrada); return r },
		} {
			r := ler()
			var gravou string
			if err := pool.QueryRow(t.Context(), `SELECT coalesce(parametros #>> '{alvo,tipo}' || ' ' || (parametros #>> '{alvo,id}'), '')
				FROM consultas_agente_interno WHERE tenant_id = $1 AND ferramenta = $2 ORDER BY id DESC LIMIT 1`, quem.TenantID, c.Nome).Scan(&gravou); err != nil {
				t.Fatal(err)
			}
			if gravou != quer || r.Erro {
				t.Errorf("%s %s gravou %q, quero %q; %+v", onde, entrada, gravou, quer, r)
			}
		}
	}
}
