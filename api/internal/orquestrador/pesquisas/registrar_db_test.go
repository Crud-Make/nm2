package pesquisas

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

const paginaDaLei = "https://www.planalto.gov.br/lei"

// semNomes é o escritório sem ninguém cadastrado.
func semNomes(context.Context, pgtype.UUID, []string) ([]string, error) { return nil, nil }

// quemPede cria um escritório com uma pessoa e devolve a origem de uma pesquisa dela.
func quemPede(t *testing.T, pool *pgxpool.Pool) ia.OrigemWeb {
	t.Helper()
	o := ia.OrigemWeb{Origem: ia.OrigemProducao, Onde: "ia jurídica"}
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) SELECT id, uuidv7()::text || '@t.br', 'Bia', 'atendente', 'x' FROM tn
		RETURNING tenant_id, id`).Scan(&o.TenantID, &o.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

type linha struct {
	origem, onde, resultado string
	usuario                 pgtype.UUID
	termos, enderecos       []string
	buscas                  int
	custo                   float64
	tudo                    string // a linha inteira, para provar o que ela não guarda
}

func linhas(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) []linha {
	t.Helper()
	rs, err := pool.Query(t.Context(), `SELECT origem, onde, resultado, usuario_id, termos, enderecos, buscas, custo_centavos::float8, p::text
		FROM pesquisas_web_documentos p WHERE tenant_id = $1 ORDER BY id`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	var out []linha
	for rs.Next() {
		var l linha
		if err := rs.Scan(&l.origem, &l.onde, &l.resultado, &l.usuario, &l.termos, &l.enderecos, &l.buscas, &l.custo, &l.tudo); err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	if err := rs.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Item 12b: a que deu erro, demorou ou o provedor recusou também fica, com o custo que houve; quem chamou recebe o mesmo de sempre.
func TestRegistrar_CadaDesfechoFicaGravado(t *testing.T) {
	pool := testebanco.Pool(t)
	usou := ia.Uso{BuscasWeb: 2, CustoCentavos: 2.5}
	cit := []ia.Citacao{{URL: paginaDaLei, Titulo: "Lei"}, {URL: paginaDaLei, Titulo: "Lei"}, {URL: "javascript:alert(1)"}}
	vencido, cancelar := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancelar()
	casos := map[string]struct {
		ctx   context.Context
		passo iateste.Passo
		quer  string
		custo float64
	}{
		"achou":                  {t.Context(), iateste.Passo{Resposta: ia.Resposta{Texto: "É de 5 anos.", Citacoes: cit, Uso: usou}}, OK, 2.5},
		"sem fonte":              {t.Context(), iateste.Passo{Resposta: ia.Resposta{Texto: "É de 5 anos.", Uso: usou}}, SemFonte, 2.5},
		"a busca falhou":         {t.Context(), iateste.Passo{Resposta: ia.Resposta{Texto: "Não sei.", BuscaFalhou: true, Uso: usou}}, Falhou, 2.5},
		"fora do ar":             {t.Context(), iateste.Falha(ia.ErrIndisponivel), Falhou, 0},
		"recusada pelo provedor": {t.Context(), iateste.Passo{Resposta: ia.Resposta{Uso: usou}, Erro: ia.ErrRecusado}, Falhou, 2.5},
		"prazo do provedor":      {t.Context(), iateste.Falha(fmt.Errorf("%w: %w", ia.ErrIndisponivel, context.DeadlineExceeded)), Demorou, 0},
		"prazo de quem chama":    {vencido, iateste.Texto("tarde demais"), Demorou, 0},
		"desligada na conta":     {t.Context(), iateste.Falha(fmt.Errorf("chamar: %w", ia.ErrPesquisaWebDesligada)), Desligada, 0},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			o := quemPede(t, pool)
			r, err := Registrar(iateste.Novo(c.passo), pool, semNomes).Conversar(ia.ComOrigemWeb(c.ctx, o), ia.Pedido{PesquisaWeb: true})
			if c.ctx.Err() == nil && (!errors.Is(err, c.passo.Erro) || r.Texto != c.passo.Resposta.Texto) {
				t.Errorf("quem chamou recebeu %q, %v", r.Texto, err)
			}
			ls := linhas(t, pool, o.TenantID)
			if len(ls) != 1 || ls[0].resultado != c.quer || ls[0].custo != c.custo || ls[0].origem != o.Origem || ls[0].onde != o.Onde || ls[0].usuario != o.UsuarioID {
				t.Fatalf("linhas = %+v, quer uma %s com custo %v", ls, c.quer, c.custo)
			}
			if c.quer == OK && (ls[0].buscas != 2 || !slices.Equal(ls[0].enderecos, []string{paginaDaLei})) {
				t.Errorf("buscas = %d, endereços = %q", ls[0].buscas, ls[0].enderecos)
			}
		})
	}
}

// O termo vai limpo, sem repetir, até 10; nada do pedido nem da resposta entra na linha.
func TestRegistrar_TermoSaiTarjadoESemOPedido(t *testing.T) {
	pool := testebanco.Pool(t)
	o := quemPede(t, pool)
	termos := []string{"prazo da indenização de Maria Aparecida Souza CPF 529.982.247-25", "prazo prescricional", "prazo prescricional", " ",
		strings.Repeat("ação de cobrança ", 11) + "529.982.247-25 fim"}
	for i := range 12 {
		termos = append(termos, fmt.Sprintf("tema %d do stj\x00", i))
	}
	m := Registrar(iateste.Novo(iateste.Passo{Resposta: ia.Resposta{Texto: "texto da página", TermosWeb: termos}}), pool, semNomes)
	_, err := m.Conversar(ia.ComOrigemWeb(t.Context(), o), ia.Pedido{PesquisaWeb: true, Estavel: "instruções do caso",
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "fatos do caso"}}})
	if err != nil {
		t.Fatal(err)
	}
	ls := linhas(t, pool, o.TenantID)
	if len(ls) != 1 || len(ls[0].termos) != 10 || ls[0].termos[1] != "prazo prescricional" || ls[0].termos[3] != "tema 0 do stj" {
		t.Fatalf("linhas = %+v, quer 10 termos sem repetir nem vazio", ls)
	}
	for _, proibido := range []string{"Maria", "Souza", "529.982", "fatos do caso", "instruções", "texto da página"} {
		if strings.Contains(ls[0].tudo, proibido) {
			t.Errorf("a linha guardou %q: %s", proibido, ls[0].tudo)
		}
	}
	if ls[0].termos[0] != "prazo da indenização de [nome] [CPF_0001]" || ls[0].termos[2] != "ação cobrança" {
		t.Errorf("termos = %q, quer o marcador à vista e, do longo, só as palavras públicas", ls[0].termos[:3])
	}
}

// Item 12b: o nome cadastrado não fica no registro em nenhuma caixa; no outro escritório não é nome de ninguém; e sem ler os nomes,
// ou com o termo que a limpeza recusa, nenhum texto fica. A pesquisa segue sempre.
func TestRegistrar_TermoSemNomeCadastrado(t *testing.T) {
	pool := testebanco.Pool(t)
	daqui, outro, falha := quemPede(t, pool), quemPede(t, pool), quemPede(t, pool)
	nomes := func(_ context.Context, tenant pgtype.UUID, palavras []string) ([]string, error) {
		switch {
		case tenant == falha.TenantID:
			return nil, errors.New("banco fora do ar")
		case tenant == outro.TenantID || !slices.Contains(palavras, "quixaba"):
			return nil, nil
		}
		return []string{"Quitéria Quixaba", "Maria da Penha", "INSS", "Vida"}, nil
	}
	termos := []string{"quiteria quixaba prazo do bpc", "lei maria da penha", "revisão da vida toda inss", "quiteria quixaba processo"}
	for nome, c := range map[string]struct {
		o    ia.OrigemWeb
		quer []string
	}{
		"daqui": {daqui, []string{"[nome] prazo do bpc", "lei maria da penha", "revisão da vida toda inss", minutas.TermoComDado}},
		"outro": {outro, termos},
		"falha": {falha, []string{minutas.TermoComDado}},
	} {
		m := Registrar(iateste.Novo(iateste.Passo{Resposta: ia.Resposta{Texto: "É de 5 anos.", TermosWeb: termos}}), pool, nomes)
		if r, err := m.Conversar(ia.ComOrigemWeb(t.Context(), c.o), ia.Pedido{PesquisaWeb: true}); err != nil || r.Texto != "É de 5 anos." {
			t.Errorf("%s: a pesquisa parou: %q, %v", nome, r.Texto, err)
		}
		if ls := linhas(t, pool, c.o.TenantID); len(ls) != 1 || !slices.Equal(ls[0].termos, c.quer) {
			t.Errorf("%s: linhas = %+v, quer os termos %q", nome, ls, c.quer)
		}
	}
}

// A do chat tem o registro dela, e o pedido sem pesquisa não é pesquisa.
func TestRegistrar_NaoGravaODoChatNemOSemPesquisa(t *testing.T) {
	pool := testebanco.Pool(t)
	o := quemPede(t, pool)
	m := Registrar(iateste.Novo(iateste.Texto("a"), iateste.Texto("b")), pool, semNomes)
	doChat := o
	doChat.Origem = ia.OrigemChat
	for _, c := range []struct {
		o   ia.OrigemWeb
		web bool
	}{{doChat, true}, {o, false}} {
		if _, err := m.Conversar(ia.ComOrigemWeb(t.Context(), c.o), ia.Pedido{PesquisaWeb: c.web}); err != nil {
			t.Fatal(err)
		}
	}
	if ls := linhas(t, pool, o.TenantID); len(ls) != 0 {
		t.Errorf("gravou %+v", ls)
	}
}

// Item 7 do pedido: sem conseguir gravar, ou sem a origem, a pesquisa segue e o log avisa sem o texto.
func TestRegistrar_FalhaAoGravarNaoDerrubaNemVazaNoLog(t *testing.T) {
	pool := testebanco.Pool(t)
	var log bytes.Buffer
	antes := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antes) })
	semTenant := quemPede(t, pool)
	semTenant.TenantID = pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	semOrigem := quemPede(t, pool)
	semOrigem.Origem = ""
	for nome, o := range map[string]ia.OrigemWeb{"escritório que não existe": semTenant, "sem origem": semOrigem, "ninguém disse nada": {}} {
		log.Reset()
		m := Registrar(iateste.Novo(iateste.Passo{Resposta: ia.Resposta{Texto: "É de 5 anos.", TermosWeb: []string{"termo secreto"},
			Citacoes: []ia.Citacao{{URL: "https://exemplo.com.br/segredo"}}}}), pool, semNomes)
		r, err := m.Conversar(ia.ComOrigemWeb(t.Context(), o), ia.Pedido{PesquisaWeb: true})
		if err != nil || r.Texto != "É de 5 anos." {
			t.Errorf("%s: a pesquisa caiu: %q, %v", nome, r.Texto, err)
		}
		if s := log.String(); !strings.Contains(s, "pesquisa na internet sem registro") || !strings.Contains(s, `"level":"ERROR"`) || strings.Contains(s, "secreto") || strings.Contains(s, "segredo") {
			t.Errorf("%s: log = %s", nome, s)
		}
	}
}
