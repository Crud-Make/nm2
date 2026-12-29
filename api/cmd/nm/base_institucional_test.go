package main

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// embedderIgual dá o mesmo vetor a todo texto: toda fonte empata, e só os filtros decidem o que volta.
type embedderIgual struct{}

func (embedderIgual) Embedar(_ context.Context, textos []string) (embedding.Resultado, error) {
	r := embedding.Resultado{}
	for range textos {
		v := make([]float32, embedding.Dimensoes)
		v[0] = 1
		r.Vetores = append(r.Vetores, v)
	}
	return r, nil
}

// materialIndexado grava as fontes do escritório, cada uma com o próprio nome no texto, e devolve a base.
func materialIndexado(t *testing.T, pool *pgxpool.Pool, e conhecimento.Embedder, admin sessao.Identidade, fontes map[string]string) *conhecimento.Servico {
	t.Helper()
	base, err := conhecimento.New(pool, e, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	base.LigarFila(fila)
	for nome, marca := range fontes {
		f, err := base.Criar(t.Context(), admin, nome, "documento", "Serviço Alfa, segundo "+nome+": R$ 123,00. senha: segredo123")
		if err != nil {
			t.Fatal(err)
		}
		var id pgtype.UUID
		if err := id.Scan(f.ID); err != nil {
			t.Fatal(err)
		}
		if err := base.Indexar(t.Context(), admin.TenantID, id); err != nil {
			t.Fatal(err)
		}
		if marca != "" {
			gravarTeste(t, pool, "UPDATE fontes_conhecimento SET "+marca+" WHERE id = $1", id)
		}
	}
	return base
}

// perguntarAoCaco grava a pergunta de quem e a responde com o classificador escolhendo dominio; volta o pedido que o
// modelo da área recebeu, inteiro.
func perguntarAoCaco(t *testing.T, pool *pgxpool.Pool, base *conhecimento.Servico, quem sessao.Identidade, dominio string) string {
	t.Helper()
	var conversa, mensagem pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por) VALUES ($1, 'agente', 'Caco', $2) RETURNING id),
			p AS (INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) SELECT $1, id, $2 FROM c)
		INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto) SELECT $1, id, $2, 'quanto custa o serviço alfa?' FROM c
		RETURNING conversa_id, id`, quem.TenantID, quem.UsuarioID).Scan(&conversa, &mensagem); err != nil {
		t.Fatal(err)
	}
	modelo := iateste.Novo(iateste.Texto(`{"dominio": "`+dominio+`", "confianca": 0.9}`), iateste.Texto("ok"))
	// identidade fixa: usuario.Modulo.Identidade não traz as áreas da pessoa
	identidade := func(context.Context, pgtype.UUID, pgtype.UUID) (sessao.Identidade, error) { return quem, nil }
	n := orquestrador.NovoInterno(pool, modelo, orquestrador.Teto{Estourado: func(context.Context, pgtype.UUID) bool { return false }},
		orquestrador.Agentes{Financeiro: financas.New(pool, nil, modelo)},
		orquestrador.Pessoas{Identidade: identidade}).ComBase(baseInstitucional(pool, base))
	if err := n.Responder(t.Context(), eventos.Recebido{TenantID: quem.TenantID, ID: mensagem, Nome: chat.EventoPerguntaAoAgente,
		Dados: eventos.Dados{"conversaId": conversa.String(), "mensagemId": mensagem.String(), "usuarioId": quem.UsuarioID.String()}}); err != nil {
		t.Fatal(err)
	}
	ps := modelo.Pedidos()
	if len(ps) != 2 {
		t.Fatalf("%s: chamadas ao modelo = %d, quero 2", dominio, len(ps))
	}
	return ps[1].Estavel + ps[1].Volatil
}

// Spec 103: a pergunta que o classificador manda para fora do acervo chega ao modelo com o material do escritório que
// quem pergunta vê, sem o de cliente, o de e-mail e o do ClickUp, e sem credencial.
func TestBaseInstitucional_ChegaAoModeloEmTodaArea(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := escritorioDoClickUp(t, pool)
	admin := sessao.Identidade{TenantID: tenant, UsuarioID: ana, Papel: sessao.Admin}
	var cliente pgtype.UUID
	if err := pool.QueryRow(t.Context(), "INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Fictício') RETURNING id", tenant).Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	base := materialIndexado(t, pool, embedderIgual{}, admin, map[string]string{"CACO-Tabela.md": "", "CACO-Direção.md": "restrita_direcao = true",
		"CACO-Financeiro.md": "areas = '{financeiro}'", "CACO-Contrato.pdf": "cliente_id = '" + cliente.String() + "'",
		"E-mail 01/02/2026 10:00 · Assunto · 18c2f3a4": "", "ClickUp · Lista": ""})
	outro, anaDoOutro := escritorioDoClickUp(t, pool)
	materialIndexado(t, pool, embedderIgual{}, sessao.Identidade{TenantID: outro, UsuarioID: anaDoOutro}, map[string]string{"CACO-Alheio.md": ""})
	semArea, daArea := atendente(t, pool, tenant), atendente(t, pool, tenant)
	daArea.Areas = []string{"financeiro"}

	for _, c := range []struct {
		nome string
		quem sessao.Identidade
		ve   string
	}{{"sem área", semArea, "CACO-Tabela.md"}, {"da área", daArea, "CACO-Tabela.md CACO-Financeiro.md"}, {"direção", admin, "CACO-Tabela.md CACO-Financeiro.md CACO-Direção.md"}} {
		for _, dominio := range []string{"nenhum", "financeiro"} {
			pedido := perguntarAoCaco(t, pool, base, c.quem, dominio)
			for _, fonte := range []string{"CACO-Tabela.md", "CACO-Financeiro.md", "CACO-Direção.md", "CACO-Contrato.pdf", "E-mail 01/02", "ClickUp · Lista", "CACO-Alheio.md"} {
				if tem := strings.Contains(pedido, "Serviço Alfa, segundo "+fonte); tem != strings.Contains(c.ve, fonte) {
					t.Errorf("%s em %s: %s no pedido = %v", c.nome, dominio, fonte, tem)
				}
			}
			if strings.Contains(pedido, "segredo123") {
				t.Errorf("%s em %s: credencial no pedido", c.nome, dominio)
			}
		}
	}
}
