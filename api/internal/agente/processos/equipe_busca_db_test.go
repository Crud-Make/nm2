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

// A equipe chama o processo pelo nome do cliente: o do contato ou o da pasta, só no tenant de quem pergunta.

// comCliente liga o processo do escritório a um contato e, com pasta, à pasta de quem o usuário é o advogado.
func comCliente(t *testing.T, pool *pgxpool.Pool, e escritorio, processo pgtype.UUID, contato, pasta, contraria string) {
	t.Helper()
	var c, p pgtype.UUID
	scan(t, pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id`,
		[]any{e.tenant, contato}, &c)
	scan(t, pool, `UPDATE processos SET contato_id = $2, ligado_por = 'equipe', parte_contraria = NULLIF($3, '') WHERE id = $1 RETURNING id`,
		[]any{processo, c, contraria}, &p)
	if pasta == "" {
		return
	}
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, $2, $3) RETURNING id`, []any{e.tenant, pasta, e.usuario}, &p)
	scan(t, pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`,
		[]any{e.tenant, p, c}, &p)
}

func TestEquipe_AchaPeloNomeDoCliente(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	comCliente(t, pool, a, a.processo, "Marta Conceição Teles", "Olívia Quixabeira d'Ávila", "Banco Alfa")
	comCliente(t, pool, b, b.processo, "Marta Conceição Teles", "Olívia Quixabeira d'Ávila", "Banco Alfa")
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	num, _ := comPrazo(t, pool, a)

	for _, busca := range []string{"Marta Conceição Teles", "Marta Teles", "teles marta", "conceicao", "Marta da Conceição",
		"MARTA  TEL", "olivia quixabeira", "Olívia d'Ávila", "banco alfa", num, num[:9]} {
		entrada, _ := json.Marshal(map[string]string{"busca": busca, "processo": busca})
		_, res := perguntarEquipe(t, pool, quem, BuscarProcessos.Nome, string(entrada))
		if res.Erro || !strings.Contains(res.Conteudo, a.processo.String()) || strings.Contains(res.Conteudo, b.processo.String()) {
			t.Errorf("buscar %q = %+v, quero só o do escritório de quem pergunta", busca, res)
		}
		if _, res = perguntarEquipe(t, pool, quem, VerProcessoDaEquipe.Nome, string(entrada)); res.Erro {
			t.Errorf("ver %q = %+v", busca, res)
		}
	}
	// "arta" está no meio do nome e "Marta Souza" só casa metade: nenhum dos dois é ela.
	for _, busca := range []string{"arta", "Marta Souza", "da", "%"} {
		entrada, _ := json.Marshal(map[string]string{"busca": busca})
		_, res := perguntarEquipe(t, pool, quem, BuscarProcessos.Nome, string(entrada))
		if res.Erro || !strings.Contains(res.Conteudo, `"processos":[]`) || !strings.Contains(res.Conteudo, "não afirme que não há processo") || strings.Contains(res.Conteudo, "<conteudo") {
			t.Errorf("buscar %q = %+v, quero nenhum, com o aviso", busca, res)
		}
	}
	if r, res := perguntarEquipe(t, pool, quem, ProporConcluirPrazo.Nome, `{"processo":"Marta Teles"}`); res.Erro || r.Acao == nil {
		t.Errorf("propor pelo nome = %+v", res)
	}
}

func TestEquipe_NomesParecidosPedemParaEscolher(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	var outro pgtype.UUID
	scan(t, pool, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '50012341720234047100') RETURNING id`, []any{a.tenant}, &outro)
	comCliente(t, pool, a, a.processo, "Marta", "Marta Quixabeira Teles", "Banco Alfa")
	comCliente(t, pool, a, outro, "Marta Quixabeira Lima", "", "")
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}

	_, res := perguntarEquipe(t, pool, quem, VerProcessoDaEquipe.Nome, `{"processo":"marta quixabeira"}`)
	if !res.Erro || !strings.Contains(res.Conteudo, "(cliente Marta, contra Banco Alfa)") ||
		!strings.Contains(res.Conteudo, "5001234-17.2023.4.04.7100 (cliente Marta Quixabeira Lima)") {
		t.Errorf("dois parecidos = %+v", res)
	}
	if _, res = perguntarEquipe(t, pool, quem, VerProcessoDaEquipe.Nome, `{"processo":"Marta Lima"}`); res.Erro || !strings.Contains(res.Conteudo, outro.String()) {
		t.Errorf("só um casa = %+v", res)
	}
}

// O prazo diz do que é, mesmo fora dos andamentos recentes, e o processo e a lista de prazos dizem quem responde.
func TestEquipe_VerProcessoDizDoQueEOPrazoEQuemResponde(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	comCliente(t, pool, a, a.processo, "Marta Teles", "Marta Teles", "")
	comPrazo(t, pool, a)
	var id pgtype.UUID
	scan(t, pool, `INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente)
		VALUES ($1, $2, 'lida', 'intimacao', 'Réplica à contestação', 'x') RETURNING movimentacao_id`, []any{a.tenant, a.movimentacao}, &id)
	for range andamentos {
		scan(t, pool, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
			VALUES ($1, $2, 'manual', now(), '2027-04-01', 'Juntada', $3) RETURNING id`, []any{a.tenant, a.processo, a.usuario}, &id)
	}
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: VerProcessoDaEquipe.Nome, Entrada: json.RawMessage(`{"processo":"Marta Teles"}`)},
		ia.Chamada{ID: "c2", Nome: LerPrazosEmAberto.Nome, Entrada: json.RawMessage(`{}`)}), iateste.Texto("pronto"))
	_, err := NovaEquipe(pool, f).ComRelatorio(usuario.New(pool).Nomes).ResponderEquipe(t.Context(), equipe.Pedido{Agora: time.Now(),
		Quem: sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	var visto struct {
		Responsaveis      []string
		TotalDeAndamentos int
		Andamentos        []struct{ Data string }
		PrazosEmAberto    []struct{ Resumo string }
	}
	if err := json.Unmarshal([]byte(iateste.Dentro(ms[len(ms)-1].Resultados[0].Conteudo)), &visto); err != nil {
		t.Fatal(err)
	}
	if len(visto.PrazosEmAberto) != 1 || visto.PrazosEmAberto[0].Resumo != "Réplica à contestação" || len(visto.Responsaveis) != 1 || visto.Responsaveis[0] != "Dra. Ana" {
		t.Errorf("ver = %+v", visto)
	}
	if lista := ms[len(ms)-1].Resultados[1].Conteudo; !strings.Contains(lista, `"responsaveis":["Dra. Ana"]`) {
		t.Errorf("a lista de prazos não diz quem responde: %s", lista)
	}
	if visto.TotalDeAndamentos != andamentos+1 || len(visto.Andamentos) != andamentos {
		t.Errorf("andamentos = %d de %d, quero %d de %d", len(visto.Andamentos), visto.TotalDeAndamentos, andamentos, andamentos+1)
	}
}
