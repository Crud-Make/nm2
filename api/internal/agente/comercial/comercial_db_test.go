package comercial

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 063 contra o Postgres: o Comercial lê só o funil de quem pergunta e só grava no ExecutarAcao.

func escritorio(t *testing.T, pool *pgxpool.Pool) sessao.Identidade {
	t.Helper()
	q := sessao.Identidade{Papel: sessao.Atendente}
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x' FROM t RETURNING tenant_id, id`).
		Scan(&q.TenantID, &q.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := funil.Etapas(t.Context(), pool, q.TenantID); err != nil { // semeia as de fábrica
		t.Fatal(err)
	}
	return q
}

func novoLead(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, nome, telefone string) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', $2, $3) RETURNING id),
		v AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM c)
		INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
		SELECT $1, c.id, 'lead', e.id, now() FROM c, etapas_funil e WHERE e.tenant_id = $1 AND e.chave = 'lead_novo'`,
		quem.TenantID, telefone, nome)
	if err != nil {
		t.Fatal(err)
	}
}

// perguntar roda a conversa com uma chamada e devolve a resposta e o que a ferramenta deu ao modelo.
func perguntar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, nome, entrada string) (equipe.Resposta, ia.Resultado) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
	r, err := New(pool, nil, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return r, ms[len(ms)-1].Resultados[0]
}

func etapaDe(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, nome string) string {
	t.Helper()
	var chave string
	err := pool.QueryRow(t.Context(), `SELECT e.chave FROM contatos_funil f JOIN contatos c ON c.id = f.contato_id
		JOIN etapas_funil e ON e.id = f.etapa_id WHERE f.tenant_id = $1 AND c.nome = $2`, quem.TenantID, nome).Scan(&chave)
	if err != nil {
		t.Fatal(err)
	}
	return chave
}

func TestComercial_LeituraSoDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := escritorio(t, pool), escritorio(t, pool)
	novoLead(t, pool, a, "Maria Souza", "5511999990001")
	novoLead(t, pool, b, "Bruno do B", "5511999990002")
	_, res := perguntar(t, pool, a, ListarEtapasFunil.Nome, `{}`)
	if res.Erro || !strings.Contains(res.Conteudo, `"quantidade":1`) || strings.Contains(res.Conteudo, `"quantidade":2`) {
		t.Errorf("etapas = %+v", res)
	}
	_, res = perguntar(t, pool, a, ListarLeadsDaEtapa.Nome, `{"etapa":"lead_novo"}`)
	if res.Erro || !strings.Contains(res.Conteudo, "Maria Souza") || strings.Contains(res.Conteudo, "Bruno") ||
		!strings.Contains(res.Conteudo, "/caixa?conversa=") {
		t.Errorf("leads da etapa = %+v", res)
	}
	_, res = perguntar(t, pool, a, VerLead.Nome, `{"nome":"Bruno"}`)
	if res.Erro || !strings.Contains(res.Conteudo, `"leads":[],"onde":"só leads em aberto`) {
		t.Errorf("A vê lead do B, ou não diz onde procurou: %+v", res)
	}
}

// Etapa com mais de 200 leads: a lista diz que cortou e em que ordem veio. ver_lead acha o nome sem o acento.
func TestComercial_ListaCortadaENomeSemAcento(t *testing.T) {
	pool := testebanco.Pool(t)
	a := escritorio(t, pool)
	novoLead(t, pool, a, "João Araújo", "5511999990001")
	_, res := perguntar(t, pool, a, ListarLeadsDaEtapa.Nome, `{"etapa":"lead_novo"}`)
	if !strings.Contains(res.Conteudo, `"ordem":"quem entrou`) || !strings.Contains(res.Conteudo, `"temMais":false,"total":1`) {
		t.Errorf("lista inteira = %s", res.Conteudo)
	}
	if _, err := pool.Exec(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			SELECT $1, 'whatsapp', 'x' || n, 'Lead ' || n FROM generate_series(1, 200) n RETURNING id)
		INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
		SELECT $1, c.id, 'lead', e.id, now() FROM c, etapas_funil e WHERE e.tenant_id = $1 AND e.chave = 'lead_novo'`, a.TenantID); err != nil {
		t.Fatal(err)
	}
	if _, res = perguntar(t, pool, a, ListarLeadsDaEtapa.Nome, `{"etapa":"lead_novo"}`); !strings.Contains(res.Conteudo, `"temMais":true,"total":201`) {
		t.Errorf("lista cortada = %.300s", res.Conteudo)
	}
	if _, res = perguntar(t, pool, a, VerLead.Nome, `{"nome":"joao araujo"}`); !strings.Contains(res.Conteudo, "João Araújo") {
		t.Errorf("ver_lead sem acento = %s", res.Conteudo)
	}
}

func TestComercial_ProporNaoGravaEExecutarGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	a := escritorio(t, pool)
	novoLead(t, pool, a, "Maria Souza", "5511999990001")
	r, res := perguntar(t, pool, a, ProporMoverEtapa.Nome, `{"lead":"maria","etapa":"qualificacao"}`)
	if res.Erro || r.Acao == nil || r.Acao.Tipo != TipoMoverEtapa || !strings.Contains(r.Acao.Resumo, "Maria Souza") ||
		etapaDe(t, pool, a, "Maria Souza") != "lead_novo" {
		t.Fatalf("proposta = %+v, %+v", r.Acao, res)
	}
	sem := a
	sem.Papel = ""
	if _, err := New(pool, nil, nil).ExecutarAcao(t.Context(), sem, *r.Acao); !errors.Is(err, ErrSemPermissao) ||
		etapaDe(t, pool, a, "Maria Souza") != "lead_novo" {
		t.Fatalf("sem papel executou: %v", err)
	}
	txt, err := New(pool, nil, nil).ExecutarAcao(t.Context(), a, *r.Acao)
	if err != nil || etapaDe(t, pool, a, "Maria Souza") != "qualificacao" || !strings.Contains(txt, "Maria Souza") {
		t.Fatalf("executar = %q, %v", txt, err)
	}
	if _, err := New(pool, nil, nil).ExecutarAcao(t.Context(), a, equipe.Acao{Tipo: "comercial.outra"}); err == nil {
		t.Error("tipo desconhecido não deu erro")
	}
}

func TestComercial_AmbiguoESemPapelNaoPropoem(t *testing.T) {
	pool := testebanco.Pool(t)
	a := escritorio(t, pool)
	novoLead(t, pool, a, "Maria Souza", "5511999990001")
	novoLead(t, pool, a, "Maria Lima", "5511999990002")
	if r, res := perguntar(t, pool, a, ProporMoverEtapa.Nome, `{"lead":"maria","etapa":"qualificacao"}`); !res.Erro || r.Acao != nil {
		t.Errorf("ambíguo = %+v, %+v", r.Acao, res)
	}
	sem := a
	sem.Papel = ""
	if r, res := perguntar(t, pool, sem, ProporMoverEtapa.Nome, `{"lead":"Maria Souza","etapa":"qualificacao"}`); !res.Erro ||
		r.Acao != nil || res.Conteudo != semPermissao {
		t.Errorf("sem papel = %+v, %+v", r.Acao, res)
	}
}
