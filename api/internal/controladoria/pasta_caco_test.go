package controladoria

import (
	"net/http"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// O CNJ acha a pasta pelo contato do cliente, sem anexo; o nome casa sem acento, com %, _ e \ como texto; a arquivada só
// aparece na busca das arquivadas; e o mesmo nome e o mesmo CNJ no outro escritório nunca vêm.
func TestBuscarPasta_CNJNomeEArquivada(t *testing.T) {
	c := novaCarteira(t)
	for _, token := range []string{"a", "b"} {
		joao, contato := c.criar(t, token, `{"nome":"João Conceição `+token+`","area":"civel"}`), c.contato(t, token, "Zap", "whatsapp")
		if st, p := c.pedir(t, token, http.MethodPut, "/v1/clientes/"+joao+"/contatos/"+contato, ""); st >= 300 {
			t.Fatalf("ligar contato = %d %v", st, p)
		}
		c.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) VALUES ($1, '50012341720264047100', $2, 'equipe') RETURNING id`,
			c.tenant[token], contato)
	}
	c.criar(t, "a", `{"nome":"100% Frete","area":"civel"}`)
	if st, p := c.pedir(t, "a", http.MethodDelete, "/v1/clientes/"+c.criar(t, "a", `{"nome":"Rosália Prado","area":"civel"}`), ""); st >= 300 {
		t.Fatalf("arquivar = %d %v", st, p)
	}
	for _, q := range []struct {
		termo            string
		ativa, arquivada []string
	}{
		{"5001234-17.2026.4.04.7100", []string{"João Conceição a"}, nil},
		{"JOAO conceicao", []string{"João Conceição a"}, nil},
		{"%", []string{"100% Frete"}, nil},
		{"_", nil, nil},
		{`\`, nil, nil},
		{"rosalia", nil, []string{"Rosália Prado"}},
	} {
		ativas, err := BuscarPasta(t.Context(), c.pool, c.tenant["a"], q.termo)
		arquivadas, errA := BuscarPastaArquivada(t.Context(), c.pool, c.tenant["a"], q.termo)
		if err != nil || errA != nil || !slices.Equal(nomesDasPastas(ativas), q.ativa) || !slices.Equal(nomesDasPastas(arquivadas), q.arquivada) {
			t.Errorf("%q = ativas %v (%v), arquivadas %v (%v)", q.termo, ativas, err, arquivadas, errA)
		}
	}
}

func nomesDasPastas(ps []PastaAchada) (nomes []string) {
	for _, p := range ps {
		nomes = append(nomes, p.Nome)
	}
	return nomes
}

// Com 50 fontes a busca trouxe tudo; com 51, devolve 50 e diz que há mais.
func TestBuscarAcervo_DizQuandoCortou(t *testing.T) {
	c := novaCarteira(t)
	quem := sessao.Identidade{TenantID: c.tenant["a"], UsuarioID: c.usuario(t, "a", "Autora"), Papel: sessao.Admin}
	for _, v := range []struct {
		de, ate int
		mais    bool
	}{{1, 50, false}, {51, 51, true}} {
		c.inserir(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto)
			SELECT $1, 'laudo ' || n, 'documento', n::text, $2, 'laudo' FROM generate_series($3::int, $4::int) n RETURNING id`,
			quem.TenantID, quem.UsuarioID, v.de, v.ate)
		if fs, mais, err := BuscarAcervo(t.Context(), c.pool, quem, pgtype.UUID{}, "laudo"); err != nil || len(fs) != 50 || mais != v.mais {
			t.Errorf("com %d fontes: %d, temMais = %v (%v)", v.ate, len(fs), mais, err)
		}
	}
}
