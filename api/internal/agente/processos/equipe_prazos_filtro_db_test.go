package processos

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

type prazosDaResposta struct {
	Total, Vencidos, ContinuaEm int
	Prazos                      []struct {
		ID, DataLimite string
		FaltamDias     int
	}
}

// chatEVoz são os dois jeitos de a pessoa chegar a ler_prazos_em_aberto.
func chatEVoz(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade) map[string]func(entrada string) ia.Resultado {
	usuarios := usuario.New(pool)
	ligada := func(m ia.Modelo) *Equipe {
		return NovaEquipe(pool, m).ComRelatorio(usuarios.Nomes).ComPessoas(usuarios.Equipe)
	}
	return map[string]func(string) ia.Resultado{
		"chat": func(entrada string) ia.Resultado {
			f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: LerPrazosEmAberto.Nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
			if _, err := ligada(f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
				Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}}); err != nil {
				t.Fatal(err)
			}
			ms := f.Pedidos()[1].Mensagens
			return ms[len(ms)-1].Resultados[0]
		},
		"voz": func(entrada string) ia.Resultado {
			r, _ := ligada(nil).ExecutarLeitura(t.Context(), quem, LerPrazosEmAberto.Nome, json.RawMessage(entrada))
			return r
		},
	}
}

// Spec 116, item 4: 70 prazos saem inteiros seguindo continuaEm, sem repetir nem pular, os a vencer primeiro, no chat (30, 30 e
// 10) e na voz, onde cada página cabe no que ela fala.
func TestLerPrazos_SetentaEmPaginas(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	for i := range 70 {
		venceEm(t, pool, a, i%9-4) // 38 a vencer e 32 vencidos, vários no mesmo dia
	}
	for onde, ler := range chatEVoz(t, pool, sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}) {
		var ids []string
		var faltam, tamanhos []int
		for de := 1; de > 0; {
			r := ler(fmt.Sprintf(`{"aPartirDe":%d}`, de))
			var v prazosDaResposta
			ler1(t, r, &v)
			if v.Total != 70 || v.Vencidos != 32 || len(v.Prazos) == 0 {
				t.Fatalf("%s a partir de %d = %+v", onde, de, v)
			}
			for _, p := range v.Prazos {
				ids, faltam = append(ids, p.ID), append(faltam, p.FaltamDias)
			}
			tamanhos = append(tamanhos, len(v.Prazos))
			if n := utf8.RuneCountInString(r.Conteudo); onde == "voz" && n > 3000 {
				t.Errorf("a página de %d da voz tem %d letras", de, n)
			}
			de = v.ContinuaEm
		}
		if len(ids) != 70 || !slices.IsSorted(faltam[:38]) || !slices.IsSorted(faltam[38:]) || faltam[0] != 0 || faltam[38] != -4 {
			t.Fatalf("%s: %d prazos, na ordem %v", onde, len(ids), faltam)
		}
		slices.Sort(ids)
		if n := len(slices.Compact(ids)); n != 70 {
			t.Errorf("%s: %d prazos diferentes, quero 70", onde, n)
		}
		if onde == "chat" && !slices.Equal(tamanhos, []int{30, 30, 10}) {
			t.Errorf("páginas do chat = %v", tamanhos)
		}
	}
}

// Spec 116, item 4: de e ate incluem os dois dias; sem de, o vencido também entra.
func TestLerPrazos_Periodo(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	for _, dias := range []int{-1, 1, 2, 4, 5} {
		venceEm(t, pool, a, dias)
	}
	dia := func(n int) string { return processo.HojeSP(time.Now()).AddDate(0, 0, n).Format(time.DateOnly) }
	for onde, ler := range chatEVoz(t, pool, sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}) {
		for entrada, quero := range map[string][]int{
			fmt.Sprintf(`{"de":%q,"ate":%q}`, dia(2), dia(4)): {2, 4},
			fmt.Sprintf(`{"ate":%q}`, dia(1)):                 {1, -1},
			fmt.Sprintf(`{"de":%q}`, dia(5)):                  {5},
			fmt.Sprintf(`{"de":%q,"ate":%q}`, dia(3), dia(3)): {},
		} {
			var v prazosDaResposta
			ler1(t, ler(entrada), &v)
			veio := []int{}
			for _, p := range v.Prazos {
				veio = append(veio, p.FaltamDias)
			}
			if !slices.Equal(veio, quero) || v.Total != len(quero) || v.ContinuaEm != 0 {
				t.Errorf("%s %s = %+v, quero %v", onde, entrada, v, quero)
			}
		}
	}
}

// Spec 116, item 4: por pessoa, o prazo é o dos processos por que ela responde; nome que não existe, serve a dois ou é de quem
// saiu da equipe é recusado com os nomes.
func TestLerPrazos_PorResponsavel(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	comAdvogado := func(nome string, ativo bool, dias int) {
		var advogado pgtype.UUID
		scan(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo)
			VALUES ($1, uuidv7()::text || '@teste.local', $2, 'atendente', 'x', $3) RETURNING id`, []any{a.tenant, nome, ativo}, &advogado)
		venceEm(t, pool, doCliente(t, pool, a, advogado), dias)
	}
	daAna := doCliente(t, pool, a, a.usuario)
	for _, dias := range []int{-2, 1, 3} {
		venceEm(t, pool, daAna, dias)
	}
	comAdvogado("Bia Lima", true, 2)
	comAdvogado("Bia Souza", true, 2)
	comAdvogado("Caio", false, 2)
	venceEm(t, pool, a, 2) // sem ninguém
	venceEm(t, pool, b, 1) // outro escritório
	amanha := processo.HojeSP(time.Now()).AddDate(0, 0, 1).Format(time.DateOnly)
	for onde, ler := range chatEVoz(t, pool, sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}) {
		for entrada, quero := range map[string][]int{
			`{"responsavel":"Ana"}`: {1, 3, -2}, `{"responsavel":"eu"}`: {1, 3, -2}, `{"responsavel":"bia lima"}`: {2},
			`{"responsavel":"eu","ate":"` + amanha + `"}`: {1, -2}, `{"responsavel":"todos"}`: {1, 2, 2, 2, 2, 3, -2},
		} {
			var v struct {
				prazosDaResposta
				Responsavel    string
				SemResponsavel int `json:"semResponsavelForaDoTotal"`
			}
			ler1(t, ler(entrada), &v)
			semNinguem := 2 // o de ninguém e o de Caio, que saiu da equipe
			if strings.Contains(entrada, "todos") || strings.Contains(entrada, "ate") {
				semNinguem = 0
			}
			if v.SemResponsavel != semNinguem {
				t.Errorf("%s %s: sem responsável = %d, quero %d", onde, entrada, v.SemResponsavel, semNinguem)
			}
			veio := []int{}
			for _, p := range v.Prazos {
				veio = append(veio, p.FaltamDias)
			}
			if !slices.Equal(veio, quero) || v.Total != len(quero) || strings.Contains(entrada, "todos") != (v.Responsavel == "") {
				t.Errorf("%s %s = %+v, quero %v", onde, entrada, v, quero)
			}
		}
		for entrada, quero := range map[string]string{
			`{"responsavel":"Bia"}`: "pergunte qual: Bia Lima, Bia Souza", `{"responsavel":"Zeca"}`: "A equipe é: Bia Lima, Bia Souza, Dra. Ana",
			`{"responsavel":"Caio"}`: "Não achei essa pessoa", `{"de":"04/01/2027"}`: "AAAA-MM-DD",
			`{"de":"2027-01-05","ate":"2027-01-04"}`: "Período invertido", `{"aPartirDe":-1}`: "a partir de 1", `{"aPartirDe":"dois"}`: "Entrada inválida",
		} {
			if r := ler(entrada); !r.Erro || !strings.Contains(r.Conteudo, quero) {
				t.Errorf("%s %s = %+v, quero a recusa com %q", onde, entrada, r, quero)
			}
		}
	}
}

// doCliente cria outro processo no escritório, do cliente da pasta de que a pessoa é advogada.
func doCliente(t *testing.T, pool *pgxpool.Pool, e escritorio, advogado pgtype.UUID) escritorio {
	t.Helper()
	scan(t, pool, `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Cliente') RETURNING id),
			c AS (INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, 'Cliente', $2) RETURNING id),
			cc AS (INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) SELECT $1, c.id, ct.id FROM c, ct)
		INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por)
			SELECT $1, '0000002' || lpad((random() * 1e13)::bigint::text, 13, '0'), id, 'equipe' FROM ct RETURNING id`, []any{e.tenant, advogado}, &e.processo)
	return e
}

// Sem filtro, o chat segue com os dois grupos de 12 e o formato de antes; a voz, que cortava essa resposta no meio, recebe uma página.
func TestLerPrazos_SemFiltro(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	for i := range 40 {
		venceEm(t, pool, a, i%8-4)
	}
	ler := chatEVoz(t, pool, sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente})
	for _, entrada := range []string{`{}`, ``, `{"responsavel":"","aPartirDe":0}`} {
		r := ler["chat"](entrada)
		var campos map[string]json.RawMessage
		var v prazosDaResposta
		ler1(t, r, &campos)
		ler1(t, r, &v)
		if got := slices.Sorted(maps.Keys(campos)); !slices.Equal(got, []string{"prazos", "temMais", "total", "vencidos"}) {
			t.Errorf("%q: campos = %q", entrada, got)
		}
		if v.Total != 40 || v.Vencidos != 20 || len(v.Prazos) != 24 || v.Prazos[0].FaltamDias != 0 || v.Prazos[11].FaltamDias != 2 || v.Prazos[12].FaltamDias != -4 {
			t.Errorf("%q = %+v", entrada, v)
		}
	}
	r := ler["voz"](`{}`)
	var v prazosDaResposta
	ler1(t, r, &v)
	if v.Total != 40 || v.ContinuaEm != len(v.Prazos)+1 || utf8.RuneCountInString(r.Conteudo) > 3000 {
		t.Errorf("voz = %+v", v)
	}
}
