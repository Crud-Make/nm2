package atendimento

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/automacao"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 063 contra o Postgres: o Atendimento lê só o tenant de quem pergunta e só grava ou envia depois do aceite.

type envioFalso struct{ pedidos []conversa.Pedido }

func (f *envioFalso) Enviar(_ context.Context, p conversa.Pedido) (conversa.Item, error) {
	f.pedidos = append(f.pedidos, p)
	return conversa.Item{}, nil
}

type automacoesFalsas struct{ regras []automacao.Regra }

func (f *automacoesFalsas) Listar(context.Context, pgtype.UUID) ([]automacao.Regra, error) {
	return f.regras, nil
}

func (f *automacoesFalsas) Ligar(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID) (automacao.Regra, error) {
	f.regras[0].Ativa = true
	return f.regras[0], nil
}

func (f *automacoesFalsas) Pausar(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID) (automacao.Regra, error) {
	return automacao.Regra{}, errors.New("não esperado")
}

type escritorio struct {
	quem            sessao.Identidade
	aberta, fechada pgtype.UUID // conversa assumida pela pessoa com a janela aberta; outra com a janela fechada
}

// novoEscritorio cria tenant, atendente e duas conversas: "Maria <sufixo>" (janela aberta) e "João <sufixo>" (fechada).
func novoEscritorio(t *testing.T, pool *pgxpool.Pool, sufixo string) escritorio {
	t.Helper()
	var e escritorio
	e.quem.Papel = sessao.Atendente
	q := func(sql string, destino []any, args ...any) {
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(destino...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	q(`INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`, []any{&e.quem.TenantID})
	q(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x') RETURNING id`, []any{&e.quem.UsuarioID}, e.quem.TenantID)
	conversaCom := `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, $3) RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, atendimento, assumida_por, janela_aberta_ate)
		SELECT $1, id, 'whatsapp', now(), 'humano', $4, now() + $5::interval FROM c RETURNING id`
	q(conversaCom, []any{&e.aberta}, e.quem.TenantID, "5511900000001", "Maria "+sufixo, e.quem.UsuarioID, "1 hour")
	q(conversaCom, []any{&e.fechada}, e.quem.TenantID, "5511900000002", "João "+sufixo, e.quem.UsuarioID, "-1 hour")
	return e
}

// perguntar roda o agente com uma chamada de ferramenta e devolve a resposta e o que a ferramenta deu ao modelo.
func perguntar(t *testing.T, a *Agente, quem sessao.Identidade, nome, entrada string) (equipe.Resposta, ia.Resultado) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
	a.modelo = f
	r, err := a.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return r, ms[len(ms)-1].Resultados[0]
}

func etiquetas(t *testing.T, pool *pgxpool.Pool, e escritorio, id pgtype.UUID) []string {
	t.Helper()
	c, err := conversa.VerConversa(t.Context(), pool, e.quem.TenantID, id)
	if err != nil {
		t.Fatal(err)
	}
	return c.Etiquetas
}

func TestLeitura_SoDoTenantDeQuemPergunta(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, "Alfa"), novoEscritorio(t, pool, "Beta")
	ag := New(pool, &envioFalso{}, &automacoesFalsas{}, nil)
	_, res := perguntar(t, ag, a.quem, ListarConversas.Nome, `{"aba":"todas"}`)
	if res.Erro || !strings.Contains(res.Conteudo, "Maria Alfa") || strings.Contains(res.Conteudo, "Beta") ||
		!strings.Contains(res.Conteudo, "conversa="+a.aberta.String()) {
		t.Errorf("listar_conversas = %+v", res)
	}
	_, res = perguntar(t, ag, a.quem, BuscarContato.Nome, `{"termo":"Maria"}`)
	if res.Erro || !strings.Contains(res.Conteudo, "Maria Alfa") || strings.Contains(res.Conteudo, "Beta") {
		t.Errorf("buscar_contato = %+v", res)
	}
	_, res = perguntar(t, ag, a.quem, VerConversa.Nome, `{"conversaId":"`+b.aberta.String()+`"}`)
	if !res.Erro || res.Conteudo != naoAchou {
		t.Errorf("ver_conversa de outro tenant = %+v", res)
	}
}
