package processos

import (
	"encoding/json"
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
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 111, item 4, contra o Postgres: os dados vêm do sistema, o cartão mostra o que será gravado e só o aceite grava.

const narrativaBoa = "O processo segue parado e merece uma consulta ao andamento nesta semana."

func pedirRelatorio(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, chamadas ...ia.Chamada) (equipe.Resposta, []ia.Resultado) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(chamadas...), iateste.Texto("pronto"))
	r, err := NovaEquipe(pool, f).ComRelatorio(usuario.New(pool).Nomes).ResponderEquipe(equipe.ComPortao(t.Context(), &equipe.Portao{Dominio: "processos", Teto: 3}),
		equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "relatório"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return r, ms[len(ms)-1].Resultados
}

func relatorioDe(alvo, busca, narrativa string) ia.Chamada {
	b, _ := json.Marshal(map[string]string{"alvo": alvo, "busca": busca, "narrativa": narrativa})
	return ia.Chamada{ID: "c1", Nome: ProporRelatorio.Nome, Entrada: b}
}

func rascunhos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) (n int) {
	t.Helper()
	scan(t, pool, `SELECT count(*) FROM documentos_producao WHERE tenant_id = $1`, []any{tenant}, &n)
	return n
}

func TestRelatorio_SoOAceiteGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, true)
	numero, _ := comPrazo(t, pool, e)
	quem := sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente}
	segunda := relatorioDe("operacao", "", narrativaBoa)
	segunda.ID = "c2"
	r, res := pedirRelatorio(t, pool, quem, relatorioDe("processo", numero, narrativaBoa), segunda)
	if r.Acao == nil || res[0].Erro || !res[1].Erro {
		t.Fatalf("quer um cartão só: %+v, %+v", r.Acao, res)
	}
	for _, p := range []string{"RELATÓRIO DO PROCESSO", "Prazos em aberto: 1", narrativaBoa, "FONTES", "/processos?aberto=" + e.processo.String(), "sem enviar a ninguém"} {
		if !strings.Contains(r.Acao.Resumo, p) {
			t.Errorf("faltou %q no cartão:\n%s", p, r.Acao.Resumo)
		}
	}
	if rascunhos(t, pool, e.tenant) != 0 {
		t.Fatal("a proposta gravou o relatório")
	}
	eq := NovaEquipe(pool, nil).ComRelatorio(usuario.New(pool).Nomes)
	for range 2 { // o segundo aceite devolve o mesmo rascunho
		texto, err := eq.ExecutarAcao(t.Context(), quem, *r.Acao)
		if err != nil || !strings.Contains(texto, linkProducao+"?documento=") || rascunhos(t, pool, e.tenant) != 1 {
			t.Fatalf("aceite = %q, %v, rascunhos = %d", texto, err, rascunhos(t, pool, e.tenant))
		}
	}
	var conteudo string
	scan(t, pool, `SELECT conteudo FROM documentos_producao WHERE tenant_id = $1`, []any{e.tenant}, &conteudo)
	if !strings.HasSuffix(r.Acao.Resumo, conteudo) {
		t.Errorf("gravou diferente do cartão:\n%s", conteudo)
	}
	quem.Papel = "leitura"
	if _, err := eq.ExecutarAcao(t.Context(), quem, *r.Acao); err == nil {
		t.Error("executou sem permissão")
	}
}

func TestRelatorio_Recusas(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	doB, _ := comPrazo(t, pool, b)
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	leitor := quem
	leitor.Papel = "leitura"
	casos := map[string]struct {
		quem sessao.Identidade
		ch   ia.Chamada
	}{
		"número inventado": {quem, relatorioDe("operacao", "", "A operação tem 987 tarefas esperando resposta.")},
		"outro escritório": {quem, relatorioDe("processo", doB, narrativaBoa)},
		"sem busca":        {quem, relatorioDe("cliente", "", narrativaBoa)},
		"sem permissão":    {leitor, relatorioDe("operacao", "", narrativaBoa)},
		"narrativa longa":  {quem, relatorioDe("operacao", "", strings.Repeat("palavra ", 200))},
	}
	for nome, c := range casos {
		if r, res := pedirRelatorio(t, pool, c.quem, c.ch); !res[0].Erro || r.Acao != nil {
			t.Errorf("%s: %s, %+v", nome, res[0].Conteudo, r.Acao)
		}
	}
}

// O rascunho é de toda a equipe: a tarefa de espaço privado não entra nem na contagem, mesmo pedida pelo admin.
func TestRelatorio_SemTarefaDeEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, true)
	var id, cliente pgtype.UUID
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`, []any{e.tenant}, &cliente)
	scan(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, motivo, cliente_id) VALUES ($1, 'Aberta', 'pessoa', 'x', $2) RETURNING id`, []any{e.tenant, cliente}, &id)
	scan(t, pool, `WITH s AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Sócios', true, 'x8') RETURNING id),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Lista', 1 FROM s RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, origem, motivo, lista_id, cliente_id) SELECT $1, 'Sigilo', 'pessoa', 'x', id, $2 FROM l RETURNING id`,
		[]any{e.tenant, cliente}, &id)
	quem := sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Admin}
	for alvo, busca := range map[string]string{"operacao": "", "cliente": "Maria Souza"} {
		ch := relatorioDe(alvo, busca, "")
		ch.Nome = VerDadosDoRelatorio.Nome
		if _, res := pedirRelatorio(t, pool, quem, ch); res[0].Erro || !strings.Contains(res[0].Conteudo, "(sem as de espaço privado): 1,") {
			t.Errorf("%s: %s", alvo, res[0].Conteudo)
		}
	}
}
