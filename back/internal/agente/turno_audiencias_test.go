package agente

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 033, decisão 10: as ferramentas da audiência no turno do Atendimento.

// audienciaDe liga o contato da conversa a um cliente com uma audiência (futura ou passada) e o barema dela; devolve
// o id da audiência. A advogada e a nota existem para conferir que não vão ao modelo.
func (c *cenario) audienciaDe(t *testing.T, tenant, contatoID pgtype.UUID, futura bool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `
		WITH u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		           VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Sigilosa', 'admin', 'x') RETURNING id),
		     cl AS (INSERT INTO clientes (tenant_id, nome, cpf_cnpj) VALUES ($1, 'Cliente', '52998224725') RETURNING id),
		     lg AS (INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) SELECT $1, id, $2 FROM cl),
		     a AS (INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, local, advogado_id, criado_por)
		           SELECT $1, cl.id, 'conciliacao', now() + CASE WHEN $3 THEN interval '5 days' ELSE interval '-5 days' END,
		                  'Fórum Central, sala 3', u.id, u.id FROM cl, u RETURNING id)
		INSERT INTO itens_barema_audiencia (tenant_id, audiencia_id, categoria, rotulo, ordem, observacao)
		SELECT $1, a.id, v.categoria, v.rotulo, v.ordem, 'nota interna' FROM a,
		       (VALUES ('geral', $4::text, 1), ('geral', $5::text, 2), ('conciliacao', 'Margem de negociação definida', 3))
		       AS v (categoria, rotulo, ordem)
		RETURNING audiencia_id`, tenant, contatoID, futura, audiencia.ItemClienteCiente, audiencia.ItemDataConfirmada,
	).Scan(&id)
	if err != nil {
		t.Fatalf("criar audiência: %v", err)
	}
	return id
}

func (c *cenario) ferramenta(t *testing.T, e *execucao, nome, entrada string) ia.Resultado {
	t.Helper()
	r, err := c.turno.chamar(t.Context(), e, ia.Chamada{ID: "1", Nome: nome, Entrada: json.RawMessage(entrada)})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (c *cenario) itemConcluido(t *testing.T, aud pgtype.UUID, rotulo string) bool {
	t.Helper()
	return c.contar(t, `SELECT count(*) FROM itens_barema_audiencia WHERE audiencia_id = $1 AND rotulo = $2
		AND status = 'concluido'`, aud, rotulo) == 1
}

func TestAudiencia_ProximaSoComOPermitido(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900330001", "quando é minha audiência?")
	c.audienciaDe(t, c.tenant, c.contatoDa(t, conv), true)
	r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: conv}, ferramentaProximaAudiencia, `{}`)
	var p struct{ Tipo, DataHora, Local string }
	if err := json.Unmarshal([]byte(r.Conteudo), &p); r.Erro || err != nil || p.Tipo != "conciliacao" ||
		p.Local != "Fórum Central, sala 3" || p.DataHora == "" {
		t.Fatalf("próxima = %+v (%s), quero tipo, data e local", r, r.Conteudo)
	}
	for _, proibido := range []string{"Sigilosa", "52998224725", "nota interna", "Margem", "acordo", "testemunha", "id"} {
		if strings.Contains(r.Conteudo, proibido) {
			t.Errorf("a próxima audiência leva %q ao modelo: %s", proibido, r.Conteudo)
		}
	}
}

func TestAudiencia_SemClienteSemAudienciaOutroTenant(t *testing.T) {
	c := novoCenario(t)
	semCliente := c.receber(t, "5511900330002", "oi")
	soPassada := c.receber(t, "5511900330003", "oi")
	c.audienciaDe(t, c.tenant, c.contatoDa(t, soPassada), false)
	comFutura := c.receber(t, "5511900330004", "oi")
	c.audienciaDe(t, c.tenant, c.contatoDa(t, comFutura), true)
	outro := novoCenario(t)
	casos := []struct {
		nome  string
		e     *execucao
		quero string
	}{
		{"sem cliente", &execucao{tenant: c.tenant, conv: semCliente}, audienciaSemCliente},
		{"só passada", &execucao{tenant: c.tenant, conv: soPassada}, audienciaNenhuma},
		{"tenant B na conversa de A", &execucao{tenant: outro.tenant, conv: comFutura}, audienciaSemCliente},
	}
	for _, caso := range casos {
		if r := c.ferramenta(t, caso.e, ferramentaProximaAudiencia, `{}`); r.Conteudo != caso.quero {
			t.Errorf("%s: %+v, quero %q", caso.nome, r, caso.quero)
		}
		if r := c.ferramenta(t, caso.e, ferramentaPreparoAudiencia, `{"item":"Cliente ciente da audiência"}`); r.Conteudo != caso.quero {
			t.Errorf("%s ao marcar: %+v, quero %q", caso.nome, r, caso.quero)
		}
	}
}

func TestAudiencia_MarcaSoOsDoisItensUmaVez(t *testing.T) {
	eventos := &logDoTeste{}
	antigo := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(eventos, nil)))
	t.Cleanup(func() { slog.SetDefault(antigo) })
	c := novoCenario(t)
	conv := c.receber(t, "5511900330005", "estou ciente, obrigado")
	aud := c.audienciaDe(t, c.tenant, c.contatoDa(t, conv), true)
	e := &execucao{tenant: c.tenant, conv: conv}
	for _, fora := range []string{`{"item":"Margem de negociação definida"}`, `{"item":"Processo revisado"}`, `{}`} {
		if r := c.ferramenta(t, e, ferramentaPreparoAudiencia, fora); !r.Erro || r.Conteudo != audienciaItemFora {
			t.Errorf("%s: %+v, quero recusa", fora, r)
		}
	}
	if c.itemConcluido(t, aud, "Margem de negociação definida") {
		t.Error("o agente marcou item fora dos dois")
	}
	entrada := `{"item":"` + audiencia.ItemDataConfirmada + `"}`
	if r := c.ferramenta(t, e, ferramentaPreparoAudiencia, entrada); r.Conteudo != audienciaMarcado {
		t.Fatalf("1ª marcação = %+v", r)
	}
	if r := c.ferramenta(t, e, ferramentaPreparoAudiencia, entrada); r.Conteudo != audienciaJaMarcado {
		t.Errorf("2ª marcação = %+v, quero já marcado", r)
	}
	if !c.itemConcluido(t, aud, audiencia.ItemDataConfirmada) || c.itemConcluido(t, aud, audiencia.ItemClienteCiente) {
		t.Error("quero só 'Data e horário confirmados' concluído")
	}
	if n := strings.Count(eventos.texto(), string(audiencia.EventoItemConcluido)); n != 1 {
		t.Errorf("evento saiu %d vezes, quero 1", n)
	}
	if n := testebanco.Eventos(t, c.pool, c.tenant, string(audiencia.EventoItemConcluido)); n != 1 {
		t.Errorf("evento no barramento %d vezes, quero 1", n)
	}
	if strings.Contains(eventos.texto(), "Data e horário") {
		t.Error("o evento leva o rótulo")
	}
}

func TestAudiencia_EnsaioNaoGrava(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900330006", "oi")
	aud := c.audienciaDe(t, c.tenant, c.contatoDa(t, conv), true)
	e := &execucao{tenant: c.tenant, conv: conv, ensaio: true}
	for _, nome := range []string{ferramentaProximaAudiencia, ferramentaPreparoAudiencia} {
		if r := c.ferramenta(t, e, nome, `{"item":"`+audiencia.ItemClienteCiente+`"}`); r.Conteudo != audienciaNoEnsaio {
			t.Errorf("%s no ensaio = %+v", nome, r)
		}
	}
	if c.itemConcluido(t, aud, audiencia.ItemClienteCiente) {
		t.Error("o ensaio gravou")
	}
}
