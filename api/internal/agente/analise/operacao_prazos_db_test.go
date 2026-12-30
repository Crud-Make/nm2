package analise

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// comSetenta dá à Ana 70 tarefas que vencem nos próximos sete dias, dez por dia, com título e hora repetidos, e devolve como o
// chat e a voz leem a operação para a Helena, da administração.
func comSetenta(t *testing.T) map[string]func(entrada string) ia.Resultado {
	t.Helper()
	pool := testebanco.Pool(t)
	quem := sessao.Identidade{Papel: sessao.Admin}
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		h AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.local', 'Helena', 'admin', 'x' FROM t RETURNING tenant_id, id),
		a AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		ts AS (INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, prazo)
			SELECT tenant_id, 'Juntar procuração ' || g % 5, 'pessoa', id, now() + interval '1 day' * (g % 7 + 1) FROM a, generate_series(1, 70) g)
		SELECT tenant_id, id FROM h`).Scan(&quem.TenantID, &quem.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	usuarios := usuario.New(pool)
	a := New(pool, usuarios.Nomes, nil, nil, nil).ComOperacao(&painel.Operador{Banco: pool, Equipe: usuarios.Equipe,
		Reunioes: func(context.Context, pgtype.UUID, time.Time, time.Time) ([]agenda.ReuniaoMarcada, error) {
			return nil, nil
		},
		Retornos: func(context.Context, pgtype.UUID, time.Time) ([]conversa.Espera, error) { return nil, nil }})
	return map[string]func(string) ia.Resultado{
		"chat": func(entrada string) ia.Resultado {
			return a.verOperacao(t.Context(), ia.Chamada{Nome: VerOperacao.Nome, Entrada: json.RawMessage(entrada)},
				equipe.Pedido{Quem: quem, Agora: time.Now()}, nil)
		},
		"voz": func(entrada string) ia.Resultado {
			r, _ := a.ExecutarLeitura(t.Context(), quem, VerOperacao.Nome, json.RawMessage(entrada))
			return r
		},
	}
}

type parteLida struct {
	Nome                           string
	Total, ForaDaLista, ContinuaEm int
	Itens                          []struct{ Link string }
}

func partes(t *testing.T, r ia.Resultado) []parteLida {
	t.Helper()
	var v struct{ Partes []parteLida }
	if err := json.Unmarshal([]byte(iateste.Dentro(r.Conteudo)), &v); err != nil || r.Erro {
		t.Fatalf("%+v: %v", r, err)
	}
	return v.Partes
}

// Spec 116, item 3: a lista de 70 sai inteira seguindo continuaEm, sem repetir nem pular, no chat (30, 30 e 10) e na voz, onde
// cada página cabe no que ela fala.
func TestVerOperacao_SetentaEmPaginas(t *testing.T) {
	for onde, ler := range comSetenta(t) {
		var links []string
		var tamanhos []int
		for de := 1; de > 0; {
			r := ler(fmt.Sprintf(`{"assunto":"prazos","parte":"TAREFAS COM PRAZO","aPartirDe":%d}`, de))
			ps := partes(t, r)
			if len(ps) != 1 || ps[0].Total != 70 || len(ps[0].Itens) == 0 {
				t.Fatalf("%s a partir de %d = %+v", onde, de, ps)
			}
			for _, it := range ps[0].Itens {
				links = append(links, it.Link)
			}
			tamanhos = append(tamanhos, len(ps[0].Itens))
			if ps[0].ForaDaLista != 70-len(links) {
				t.Errorf("%s a partir de %d: fora da lista = %d, quero %d", onde, de, ps[0].ForaDaLista, 70-len(links))
			}
			if n := utf8.RuneCountInString(r.Conteudo); onde == "voz" && n > 3000 {
				t.Errorf("a página de %d da voz tem %d letras", de, n)
			}
			de = ps[0].ContinuaEm
		}
		slices.Sort(links)
		if n := len(slices.Compact(links)); n != 70 || len(links) != 70 {
			t.Errorf("%s: %d itens, %d diferentes, quero 70", onde, len(links), n)
		}
		if onde == "chat" && !slices.Equal(tamanhos, []int{30, 30, 10}) {
			t.Errorf("páginas do chat = %v", tamanhos)
		}
	}
}

// Spec 116, item 2: a pergunta com período traz só o dos dois dias, e a resposta diz de que dia a que dia leu.
func TestVerOperacao_PrazosDaPessoaNoPeriodo(t *testing.T) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	amanha := time.Now().In(sp).AddDate(0, 0, 1)
	for onde, ler := range comSetenta(t) {
		r := ler(fmt.Sprintf(`{"assunto":"prazos","pessoa":"Ana","de":%q,"ate":%q}`,
			amanha.Format(time.DateOnly), amanha.AddDate(0, 0, 1).Format(time.DateOnly)))
		ps := partes(t, r)
		if len(ps) != 6 || ps[1].Nome != "tarefas com prazo" || ps[1].Total != 20 || ps[1].ContinuaEm != len(ps[1].Itens)+1 {
			t.Errorf("%s = %+v", onde, ps)
		}
		if quero := "de " + amanha.Format("02/01/2006") + " a "; !strings.Contains(r.Conteudo, quero) {
			t.Errorf("%s não diz o período: %s", onde, r.Conteudo)
		}
		if r = ler(`{"assunto":"prazos","de":"2027-02-30"}`); !r.Erro || !strings.Contains(r.Conteudo, "AAAA-MM-DD") {
			t.Errorf("%s: dia que não existe = %+v", onde, r)
		}
	}
}
