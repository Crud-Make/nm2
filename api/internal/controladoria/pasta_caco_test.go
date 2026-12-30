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
		{"Seu Dr. João", []string{"João Conceição a"}, nil},
		{"dona rosalia", nil, []string{"Rosália Prado"}},
		{"Dona", nil, nil},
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

// Spec 116, item 31: quem tem o nome procurado em palavra inteira vale antes de quem só o tem dentro de outra, mesmo com a pasta arquivada
// ou depois do corte da busca; sem ninguém assim, o pedaço do nome ainda acha.
func TestBuscarPasta_NomeInteiroVenceOPedaco(t *testing.T) {
	c := novaCarteira(t)
	c.inserir(t, `INSERT INTO clientes (tenant_id, nome, arquivado_em) VALUES ($1, 'Ivo Ramos', now()) RETURNING id`, c.tenant["a"])
	c.inserir(t, `INSERT INTO clientes (tenant_id, nome) SELECT $1, 'Ana' || chr(96 + n) || 'bela' FROM generate_series(1, 25) n RETURNING id`, c.tenant["a"])
	for _, n := range []string{"Ivonete Lima", "Zilda Ana"} {
		c.criar(t, "a", `{"nome":"`+n+`","area":"civel"}`)
	}
	for _, q := range []struct {
		termo            string
		ativa, arquivada []string
	}{
		{"Ivo", nil, []string{"Ivo Ramos"}},
		{"seu Ivo", nil, []string{"Ivo Ramos"}},
		{"Ivone", []string{"Ivonete Lima"}, nil},
		{"Ana", []string{"Zilda Ana"}, nil},
	} {
		ativas, err := BuscarPasta(t.Context(), c.pool, c.tenant["a"], q.termo)
		arquivadas, errA := BuscarPastaArquivada(t.Context(), c.pool, c.tenant["a"], q.termo)
		if err != nil || errA != nil || !slices.Equal(nomesDasPastas(ativas), q.ativa) || !slices.Equal(nomesDasPastas(arquivadas), q.arquivada) {
			t.Errorf("%q = ativas %v (%v), arquivadas %v (%v)", q.termo, ativas, err, arquivadas, errA)
		}
	}
}

// Spec 115, item 13b: o nome escrito de ouvido acha a pasta ativa e a arquivada, só do escritório, e o que soa igual vence o que
// tem uma letra errada. BuscarPasta, que as ações usam, continua sem achar.
func TestPastasParecidas(t *testing.T) {
	c := novaCarteira(t)
	for _, n := range []string{"Maria Umbuzeiro Fictícia", "Marcos Fictício", "Mário Fictício", "Wellington Fictício", "Wellinton Fictício", "Loja 5001234"} {
		c.criar(t, "a", `{"nome":"`+n+`","area":"civel"}`)
	}
	c.criar(t, "b", `{"nome":"Rui Umbuzeiro Alheio","area":"civel"}`)
	c.inserir(t, `INSERT INTO clientes (tenant_id, nome, arquivado_em) VALUES ($1, 'Thiago de Souza Braz', now()) RETURNING id`, c.tenant["a"])
	c.inserir(t, `INSERT INTO clientes (tenant_id, nome) SELECT $1, 'Luiz ' || n FROM generate_series(1, 25) n RETURNING id`, c.tenant["a"])
	for _, q := range []struct {
		termo string
		quer  []string
	}{
		{"Umbuseiro", []string{"Maria Umbuzeiro Fictícia"}},
		{"tiago bras", []string{"Thiago de Souza Braz (arquivada)"}},
		{"Welington", []string{"Wellington Fictício"}},
		{"Marcelo", nil},
		{"Maria Ficticio", nil},
		{"Loja 5001235", nil},
		{"da", nil},
		{" ", nil},
	} {
		ps, err := PastasParecidas(t.Context(), c.pool, c.tenant["a"], q.termo)
		var nomes []string
		for _, p := range ps {
			if p.Arquivada {
				p.Nome += " (arquivada)"
			}
			nomes = append(nomes, p.Nome)
		}
		if err != nil || !slices.Equal(nomes, q.quer) {
			t.Errorf("%q = %v (%v), quer %v", q.termo, nomes, err, q.quer)
		}
	}
	if ps, err := PastasParecidas(t.Context(), c.pool, c.tenant["a"], "Luis"); err != nil || len(ps) != MaxPastas+1 {
		t.Errorf("25 parecidas = %d (%v), quer %d", len(ps), err, MaxPastas+1)
	}
	if ps, err := BuscarPasta(t.Context(), c.pool, c.tenant["a"], "Umbuseiro"); err != nil || len(ps) != 0 {
		t.Errorf("a busca exata passou a trazer a parecida: %v (%v)", ps, err)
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
		if fs, mais, err := BuscarAcervo(t.Context(), c.pool, semTravadas, quem, pgtype.UUID{}, "laudo"); err != nil || len(fs) != 50 || mais != v.mais {
			t.Errorf("com %d fontes: %d, temMais = %v (%v)", v.ate, len(fs), mais, err)
		}
	}
}
