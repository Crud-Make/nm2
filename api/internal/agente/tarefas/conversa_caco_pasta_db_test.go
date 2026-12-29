package tarefas

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// pastaFalsa autoriza pelo banco, como a controladoria; o resto da porta não entra na ferramenta (tarefa sem anexo).
type pastaFalsa struct {
	tarefa.PastaDoCliente
	pool *pgxpool.Pool
}

func (p pastaFalsa) Autorizado(ctx context.Context, tenant, cliente pgtype.UUID) (bool, error) {
	return controladoria.ClienteAutorizado(ctx, p.pool, tenant, cliente)
}

func vincular(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, tarefaID pgtype.UUID, cliente string) ia.Resultado {
	t.Helper()
	f := iateste.Novo(chamada(VincularTarefaAPasta.Nome, `{"tarefaId":"`+tarefaID.String()+`","cliente":"`+cliente+`"}`),
		iateste.Texto("pronto"))
	u := usuario.New(pool)
	c := NovaConversa(pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, f).ComPasta(pastaFalsa{pool: pool})
	ctx := equipe.ComPortao(t.Context(), &equipe.Portao{Teto: equipe.NivelExecutivo}) // a pessoa pediu e o escritório liberou
	if _, err := c.ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "é da Maria"}}}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return ms[len(ms)-1].Resultados[0]
}

// cenarioPasta é a tarefa importada com uma subtarefa, sem cliente, e um segundo cliente autorizado.
type cenarioPasta struct {
	escritorio
	quem            sessao.Identidade
	tar, sub, outro pgtype.UUID
	clienteDe       func(pgtype.UUID) pgtype.UUID
	acoes           func() int
}

func novoCenarioPasta(t *testing.T, pool *pgxpool.Pool) cenarioPasta {
	t.Helper()
	c := cenarioPasta{escritorio: novoEscritorio(t, pool)}
	c.quem = sessao.Identidade{TenantID: c.tenant, UsuarioID: c.usuario, Papel: sessao.Atendente}
	scan(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'Importada', 'pessoa') RETURNING id`, &c.tar, c.tenant)
	scan(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, tarefa_pai_id) VALUES ($1, 'Sub', 'pessoa', $2) RETURNING id`, &c.sub, c.tenant, c.tar)
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'João', true) RETURNING id`, &c.outro, c.tenant)
	c.clienteDe = func(id pgtype.UUID) (cli pgtype.UUID) {
		scan(t, pool, `SELECT cliente_id FROM tarefas WHERE tenant_id = $1 AND id = $2`, &cli, c.tenant, id)
		return cli
	}
	c.acoes = func() (n int) {
		scan(t, pool, `SELECT count(*) FROM caco_acoes WHERE tenant_id = $1 AND tipo = 'vincular_tarefa_a_pasta'
			AND criado_id = $2 AND cliente_id IS NOT NULL`, &n, c.tenant, c.tar)
		return n
	}
	return c
}

func autorizar(t *testing.T, pool *pgxpool.Pool, cliente pgtype.UUID, sim bool) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET processamento_autorizado = $2 WHERE id = $1`, cliente, sim); err != nil {
		t.Fatal(err)
	}
}

// Spec 100, item D: cliente sem processamento autorizado volta como recusa ao Caco, sem ligar nem gravar ação.
func TestConversa_VincularTarefaAPasta_SemAutorizacao(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioPasta(t, pool)
	autorizar(t, pool, c.cliente, false)
	res := vincular(t, pool, c.quem, c.tar, "Maria Souza")
	if !res.Erro || !strings.Contains(res.Conteudo, "processamento autorizado") || c.clienteDe(c.tar).Valid || c.acoes() != 0 {
		t.Fatalf("sem autorização: %+v, cliente = %v, ações = %d", res, c.clienteDe(c.tar), c.acoes())
	}
}

// Spec 100, item D: o Caco liga a tarefa (com a subtarefa) ao cliente dito e grava a ação com o cliente; repetir não
// grava outra; a tarefa já do cliente não troca para outro.
func TestConversa_VincularTarefaAPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioPasta(t, pool)
	autorizar(t, pool, c.cliente, true)
	if res := vincular(t, pool, c.quem, c.tar, "Maria Souza"); res.Erro || c.clienteDe(c.tar) != c.cliente || c.clienteDe(c.sub) != c.cliente || c.acoes() != 1 {
		t.Fatalf("ligar: %+v, cliente = %v, sub = %v, ações = %d", res, c.clienteDe(c.tar), c.clienteDe(c.sub), c.acoes())
	}
	if res := vincular(t, pool, c.quem, c.tar, "Maria Souza"); res.Erro || c.acoes() != 1 {
		t.Fatalf("repetir: %+v, ações = %d", res, c.acoes())
	}
	if res := vincular(t, pool, c.quem, c.tar, "João"); !res.Erro || !strings.Contains(res.Conteudo, "outro cliente") || c.clienteDe(c.tar) != c.cliente {
		t.Fatalf("outro cliente: %+v, cliente = %v", res, c.clienteDe(c.tar))
	}
}

// O cliente vem como a pessoa disse: o cartão mostra o nome dele e o título da tarefa, nada muda antes do aceite, e o
// aceite liga os dois que ela viu, uma vez.
func TestVincularTarefaAPasta_CartaoComONome(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioPasta(t, pool)
	autorizar(t, pool, c.cliente, true)
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET cpf_cnpj = '529.982.247-25' WHERE id = $1`, c.cliente); err != nil {
		t.Fatal(err)
	}
	_, pt := pedirVinculo(t, pool, c.quem, c.tar, "52998224725", false)
	if pt.Proposta == nil || pt.Proposta.Tipo != AcaoVincular || c.clienteDe(c.tar).Valid || c.acoes() != 0 {
		t.Fatalf("proposta = %+v, cliente = %v, ações = %d", pt.Proposta, c.clienteDe(c.tar), c.acoes())
	}
	contem(t, pt.Proposta.Resumo, "Importada", "Maria Souza")
	u := usuario.New(pool)
	conversa := NovaConversa(pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, nil).ComPasta(pastaFalsa{pool: pool})
	for range 2 {
		texto, err := conversa.ExecutarAcao(t.Context(), c.quem, *pt.Proposta)
		if err != nil || !strings.Contains(texto, "Maria Souza") || c.clienteDe(c.tar) != c.cliente || c.acoes() != 1 {
			t.Fatalf("aceite = %q, %v, cliente = %v, ações = %d", texto, err, c.clienteDe(c.tar), c.acoes())
		}
	}
	alheio := novoEscritorio(t, pool)
	_, err := conversa.ExecutarAcao(t.Context(), sessao.Identidade{TenantID: alheio.tenant, UsuarioID: alheio.usuario, Papel: sessao.Admin}, *pt.Proposta)
	if nf, ok := errors.AsType[*equipe.NaoFeita](err); !ok || nf.Motivo != tarefaNaoEncontrada {
		t.Errorf("outro escritório aceitou: %v", err)
	}
}

// Dois clientes que casam: a pessoa é perguntada, sem cartão e sem escolha; o nome inteiro de um deles escolhe.
func TestVincularTarefaAPasta_HomonimoPergunta(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioPasta(t, pool)
	var irma pgtype.UUID
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Maria Souza Lima', true) RETURNING id`, &irma, c.tenant)
	res, pt := pedirVinculo(t, pool, c.quem, c.tar, "maria", false)
	if !res.Erro || pt.Proposta != nil || c.clienteDe(c.tar).Valid {
		t.Fatalf("homônimo: %+v, %+v", res, pt.Proposta)
	}
	contem(t, res.Conteudo, "pergunte qual", "Maria Souza, ", "Maria Souza Lima")
	if _, pt = pedirVinculo(t, pool, c.quem, c.tar, "maria souza", false); pt.Proposta == nil || strings.Contains(pt.Proposta.Resumo, "Lima") {
		t.Errorf("o nome inteiro não escolheu: %+v", pt.Proposta)
	}
}
