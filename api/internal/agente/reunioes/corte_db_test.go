package reunioes

import (
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Com 50 reuniões de outros clientes antes da dele, o nome sem acento ainda acha a reunião e o cliente; a lista cortada e
// a busca vazia dizem que não viram tudo.
func TestNomeSemAcento_AlemDoCorte(t *testing.T) {
	c := novaCena(t)
	a := c.escritorio(t, "João Araújo")
	inicio := proximaSegunda14h()
	c.exec(t, `INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
		VALUES ($1, $2, 'ev', $3, $4, 'ia', uuidv7())`, a.tenant, a.conversa, inicio.AddDate(0, 1, 0), inicio.AddDate(0, 1, 0).Add(time.Hour))
	c.exec(t, `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
				SELECT $1, 'whatsapp', 'x' || n, 'Outro ' || n FROM generate_series(1, 50) n RETURNING id),
			cv AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM ct RETURNING id)
		INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
		SELECT $1, id, 'ev', $2::timestamptz, $2::timestamptz + interval '1 hour', 'ia', uuidv7() FROM cv`, a.tenant, inicio)
	dia, hora := inicio.Format(time.DateOnly), inicio.Format("2006-01-02T15:04")
	for _, caso := range []struct {
		nome, entrada, quer string
		propoe              bool
	}{
		{ListarReunioesDoPeriodo.Nome, `{"de":"` + dia + `","ate":"` + dia + `"}`, `"temMais":true`, false},
		{ListarReunioesDoPeriodo.Nome, `{"de":"2020-01-01","ate":"2020-01-02"}`, `"reunioes":[],"temMais":false`, false},
		{ListarReunioesDoPeriodo.Nome, `{"de":"2020-01-01","ate":"2020-01-02"}`, "marcado pelo link", false},
		{ProporDesmarcarReuniao.Nome, `{"cliente":"joao araujo"}`, "João Araújo", true},
		{ProporDesmarcarReuniao.Nome, `{"cliente":"Ninguém"}`, "nos próximos 12 meses", false},
		{ProporMarcarReuniao.Nome, `{"cliente":"JOAO ARAUJO","inicio":"` + hora + `"}`, "João Araújo", true},
		{ProporMarcarReuniao.Nome, `{"cliente":"outro","inicio":"` + hora + `"}`, "Pode haver outros", false},
		{ProporMarcarReuniao.Nome, `{"cliente":"Ninguém","inicio":"` + hora + `"}`, "entre os contatos com conversa", false},
	} {
		r, res := c.perguntar(t, identidade(a, sessao.Atendente), caso.nome, caso.entrada)
		if !strings.Contains(res.Conteudo, caso.quer) || (r.Acao != nil) != caso.propoe {
			t.Errorf("%s %s = %.300s, ação %+v; quer %q", caso.nome, caso.entrada, res.Conteudo, r.Acao, caso.quer)
		}
	}
}

// Os livres são exemplos: a saída diz que há mais e até que dia olhou, mesmo quando pediram mais longe.
func TestLivres_DizAteOndeOlhou(t *testing.T) {
	c := novaCena(t)
	longe := time.Now().AddDate(0, 2, 0).Format(time.RFC3339)
	_, res := c.perguntar(t, identidade(c.escritorio(t), sessao.Atendente), LerHorariosLivres.Nome, `{"ate":"`+longe+`"}`)
	limite := time.Now().Add(14 * 24 * time.Hour).In(fusoSP).Format("até 02/01/2006")
	if res.Erro || !strings.Contains(res.Conteudo, `"temMais":true`) || !strings.Contains(res.Conteudo, limite) {
		t.Errorf("livres = %s; quer temMais e %q", res.Conteudo, limite)
	}
}
