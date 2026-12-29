package atendimento

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// A leitura cortada diz que há mais, a inteira diz que não, e a de conversas diz que arquivada fica de fora.
func TestLeitura_DizSeCortou(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, "Alfa")
	ag := New(pool, &envioFalso{}, &automacoesFalsas{}, nil)
	confere := func(quer string) {
		t.Helper()
		for nome, entrada := range map[string]string{ListarConversas.Nome: `{"aba":"todas"}`, BuscarContato.Nome: `{"termo":"alfa"}`,
			VerConversa.Nome: `{"conversaId":"` + e.aberta.String() + `"}`} {
			_, res := perguntar(t, ag, e.quem, nome, entrada)
			if res.Erro || !strings.Contains(res.Conteudo, quer) ||
				nome == ListarConversas.Nome && !strings.Contains(res.Conteudo, `"onde":"só conversas não arquivadas"`) {
				t.Errorf("%s = %.300s; quer %s", nome, res.Conteudo, quer)
			}
		}
	}
	confere(`"temMais":false`)
	if _, err := pool.Exec(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
				SELECT $1, 'whatsapp', 'x' || n, 'Alfa ' || n FROM generate_series(1, 19) n RETURNING id),
			v AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM c)
		INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		SELECT $1, $2, 'whatsapp', 'm' || n, 'entrada', 'text', '{}', 'recebida', now() - n * interval '1 minute' FROM generate_series(1, 11) n`,
		e.quem.TenantID, e.aberta); err != nil {
		t.Fatal(err)
	}
	confere(`"temMais":true`)
}
