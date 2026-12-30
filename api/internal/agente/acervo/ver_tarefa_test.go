package acervo

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// pedidoDe é a pergunta de alguém do escritório tenant.
func pedidoDe(tenant pgtype.UUID) equipe.Pedido {
	p := equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "o que tem na tarefa #86adx58y4?"}}}
	p.Quem.TenantID = tenant
	return p
}

// Spec 091, 3ª rodada, item 3: ver_tarefa_clickup lê pelo tenant de quem pergunta e pelo ID exato (sem o # do ClickUp).
func TestVerTarefa_PeloTenantDeQuemPerguntaEIDExato(t *testing.T) {
	tenant := pgtype.UUID{Bytes: [16]byte{5}, Valid: true}
	var lido pgtype.UUID
	var idLido string
	base := func(_ context.Context, quem sessao.Identidade, id string) (any, error) {
		lido, idLido = quem.TenantID, id
		return map[string]string{"titulo": "Pedir CNIS"}, nil
	}
	c := ia.Chamada{ID: "1", Nome: VerTarefaClickUp.Nome, Entrada: []byte(`{"id":" #86adx58y4 "}`)}
	r, ok := chamarVerTarefa(context.Background(), base, c, pedidoDe(tenant))
	if !ok || r.Erro || lido != tenant || idLido != "86adx58y4" || !strings.Contains(r.Conteudo, "Pedir CNIS") {
		t.Fatalf("ok=%v tenant=%v id=%q resultado=%+v", ok, lido, idLido, r)
	}
}

// ID que não existe no NM nem no acervo volta dito assim e não conta como material achado (o guardrail SemAcervo vale).
func TestVerTarefa_NaoEncontradaNuncaInventada(t *testing.T) {
	base := func(context.Context, sessao.Identidade, string) (any, error) { return nil, ErrTarefaNaoEncontrada }
	c := ia.Chamada{ID: "1", Nome: VerTarefaClickUp.Nome, Entrada: []byte(`{"id":"zz99zz99z"}`)}
	r, ok := chamarVerTarefa(context.Background(), base, c, pedidoDe(pgtype.UUID{Valid: true}))
	if ok || !strings.Contains(r.Conteudo, "tarefa zz99zz99z não encontrada no NM nem no acervo") {
		t.Fatalf("ok=%v resultado=%+v", ok, r)
	}
}

// Spec 092, regra 1: tarefa só em fonte escondida pela área é "sem acesso", gravada como negada, nunca "não existe".
func TestVerTarefa_EscondidaPelaAreaSemAcesso(t *testing.T) {
	base := func(context.Context, sessao.Identidade, string) (any, error) { return nil, ErrTarefaSemAcesso }
	var regs []equipe.Registro
	ctx := equipe.ComRegistro(context.Background(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
	c := ia.Chamada{ID: "1", Nome: VerTarefaClickUp.Nome, Entrada: []byte(`{"id":"zz99zz99z"}`)}
	r, ok := chamarVerTarefa(ctx, base, c, pedidoDe(pgtype.UUID{Valid: true}))
	if ok || !strings.HasPrefix(r.Conteudo, "Sem acesso") || len(regs) != 1 || regs[0].Resultado != equipe.ResultadoNegada ||
		regs[0].Motivo != equipe.MotivoSemAcesso || string(regs[0].Parametros) != alvoNegado {
		t.Fatalf("ok=%v resultado=%+v regs=%+v", ok, r, regs)
	}
}

// alvoNegado é a tarefa que se tentou ler: a direção sabe qual foi, só pelo ID (spec 116, item 13).
const alvoNegado = `{"alvo":{"tipo":"tarefa","id":"zz99zz99z"}}`

// Tarefa de cliente travado: o Caco diz que é da direção, nunca que ela não existe, e o registro sai como negada.
func TestVerTarefa_ClienteTravado(t *testing.T) {
	base := func(context.Context, sessao.Identidade, string) (any, error) { return nil, ErrTarefaTravada }
	var regs []equipe.Registro
	ctx := equipe.ComRegistro(context.Background(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
	c := ia.Chamada{ID: "1", Nome: VerTarefaClickUp.Nome, Entrada: []byte(`{"id":"zz99zz99z"}`)}
	r, ok := chamarVerTarefa(ctx, base, c, pedidoDe(pgtype.UUID{Valid: true}))
	if ok || !r.Erro || !strings.Contains(r.Conteudo, "só da direção") || len(regs) != 1 || regs[0].Resultado != equipe.ResultadoNegada ||
		string(regs[0].Parametros) != alvoNegado {
		t.Fatalf("ok=%v resultado=%+v regs=%+v", ok, r, regs)
	}
}

// Entrada que não é um ID do ClickUp é recusada sem consultar o banco.
func TestVerTarefa_IDInvalidoNaoConsulta(t *testing.T) {
	chamou := false
	base := func(context.Context, sessao.Identidade, string) (any, error) { chamou = true; return nil, nil }
	for _, entrada := range []string{`{"id":""}`, `{"id":"86adx 58y4"}`, `{"id":"https://app.clickup.com/t/86adx58y4"}`, `[]`} {
		c := ia.Chamada{ID: "1", Nome: VerTarefaClickUp.Nome, Entrada: []byte(entrada)}
		if r, ok := chamarVerTarefa(context.Background(), base, c, pedidoDe(pgtype.UUID{Valid: true})); ok || !r.Erro || chamou {
			t.Fatalf("%s: ok=%v chamou=%v resultado=%+v", entrada, ok, chamou, r)
		}
	}
}
